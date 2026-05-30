// Package projectfs is the shared, host-aware filesystem contract behind the
// dashboard "Projects" feature: a project is a host folder (git repo, nested
// worktree, submodule, or plain folder) that callers browse, read, and attach
// persistent tmux terminals to.
//
// Splitting this logic out of platform/dashboard/apiserver lets the same
// path-resolution, tree-listing, file-reading, git-classification, and
// tmux-bridging primitives be reused by other host-aware surfaces without
// pulling in the apiserver's HTTP/pgx machinery. Every export here is pure
// filesystem/process work — no database, no http.ResponseWriter.
package projectfs

import (
	"encoding/base64"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// FileNode is the wire shape for a single tree entry. Path is relative to the
// project root ("" means the root itself); tree listings return the direct
// children of a requested path only (lazy, one level deep).
type FileNode struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"is_dir"`
	Size  int64  `json:"size"`
}

// MaxFileBytes caps ReadFileContents: refuse to serve anything bigger so we
// never buffer a huge blob into memory.
const MaxFileBytes int64 = 1 << 20 // 1 MiB

var (
	// ErrEscape is returned when a resolved path would leave the project root.
	ErrEscape = errors.New("path escapes project root")
	// ErrTooLarge is returned when a file exceeds MaxFileBytes.
	ErrTooLarge = errors.New("file too large")
	// ErrNotDir is returned when a directory was expected but the target is a
	// regular file (or vice versa, for the file reader).
	ErrNotDir = errors.New("not a directory")
)

// ResolveInRoot canonicalizes a caller-supplied relative path against a project
// root and guarantees the result stays inside that root, returning the
// absolute, symlink-resolved path. The guard is layered: strip a leading slash
// (treat it as relative-to-root, not absolute), join+Clean against the root so
// any ".." that would escape "/" collapses, then EvalSymlinks and re-check the
// resolved path is still root or under root+sep — so a symlink inside the tree
// can't be used to escape.
func ResolveInRoot(root, rel string) (string, error) {
	root = filepath.Clean(root)
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}

	rel = strings.TrimSpace(rel)
	// Treat a leading slash as relative-to-root, not absolute.
	rel = strings.TrimPrefix(rel, "/")
	clean := filepath.Clean("/" + rel) // collapses ".." that would escape "/"
	clean = strings.TrimPrefix(clean, "/")

	abs := filepath.Join(root, clean)
	abs = filepath.Clean(abs)

	// Re-resolve symlinks on the target when it exists; a non-existent path
	// (EvalSymlinks errors) is fine to keep as-is for the under-root check —
	// os.ReadDir/os.Open will then surface the not-found.
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}

	if abs != root && !strings.HasPrefix(abs, root+string(os.PathSeparator)) {
		return "", ErrEscape
	}
	return abs, nil
}

// relFromRoot renders an absolute path back as a forward-slash relative path
// from the project root ("" for the root itself), for the FileNode wire shape.
func relFromRoot(root, abs string) string {
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == "." {
		return ""
	}
	return filepath.ToSlash(rel)
}

// BuildTree lists the direct children of root/rel (one level deep), directories
// first then files, each group sorted alphabetically by name. root is
// symlink-resolved internally so the returned Paths are relative to the
// canonical root.
func BuildTree(root, rel string) ([]FileNode, error) {
	root = filepath.Clean(root)
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}

	abs, err := ResolveInRoot(root, rel)
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(abs)
	if err != nil {
		return nil, err
	}

	out := make([]FileNode, 0, len(entries))
	for _, e := range entries {
		child := filepath.Join(abs, e.Name())
		var size int64
		if info, ierr := e.Info(); ierr == nil {
			size = info.Size()
		}
		out = append(out, FileNode{
			Name:  e.Name(),
			Path:  relFromRoot(root, child),
			IsDir: e.IsDir(),
			Size:  size,
		})
	}
	// Directories first, then files; each group alphabetical by name.
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// FileContents is the result of ReadFileContents. Encoding is "utf8" for text
// (per http.DetectContentType) or "base64" for binary content. Truncated is
// always false today (oversize files error rather than truncate) but is part of
// the wire shape for forward compatibility.
type FileContents struct {
	Path      string `json:"path"`
	Contents  string `json:"contents"`
	Encoding  string `json:"encoding"`
	Size      int64  `json:"size"`
	Truncated bool   `json:"truncated"`
}

// ReadFileContents reads the file at root/rel. It returns ErrNotDir when the
// target is a directory, ErrTooLarge when it exceeds MaxFileBytes, and
// otherwise the contents — encoded "utf8" for text content (per
// http.DetectContentType) or "base64" for binary. Underlying os errors
// (not-found, permission) are returned as-is.
func ReadFileContents(root, rel string) (*FileContents, error) {
	root = filepath.Clean(root)
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}

	abs, err := ResolveInRoot(root, rel)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, ErrNotDir
	}
	if info.Size() > MaxFileBytes {
		return nil, ErrTooLarge
	}

	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}

	// http.DetectContentType sniffs the first 512 bytes; anything that isn't a
	// text/* type (or JSON/XML) is treated as binary and base64-encoded.
	ctype := http.DetectContentType(data)
	isText := strings.HasPrefix(ctype, "text/") ||
		strings.HasPrefix(ctype, "application/json") ||
		strings.HasPrefix(ctype, "application/xml")

	fc := &FileContents{
		Path:      relFromRoot(root, abs),
		Size:      info.Size(),
		Truncated: false,
	}
	if isText {
		fc.Contents = string(data)
		fc.Encoding = "utf8"
	} else {
		fc.Contents = base64.StdEncoding.EncodeToString(data)
		fc.Encoding = "base64"
	}
	return fc, nil
}
