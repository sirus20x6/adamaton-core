package projectfs

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// DetectType classifies a folder by how it relates to git:
//
//	folder     — no .git entry
//	git-repo   — .git is a directory (a normal clone / main worktree)
//	worktree   — .git is a file pointing into .../.git/worktrees/...
//	submodule  — .git is a file pointing into .../.git/modules/...
//
// A linked worktree and a submodule both use a `.git` *file* (a gitdir pointer)
// rather than a directory; we read it to tell them apart.
func DetectType(dir string) string {
	gitPath := filepath.Join(dir, ".git")
	info, err := os.Lstat(gitPath)
	if err != nil {
		return "folder"
	}
	if info.IsDir() {
		return "git-repo"
	}
	// .git is a file: "gitdir: <path>".
	data, err := os.ReadFile(gitPath)
	if err != nil {
		return "git-repo"
	}
	pointer := strings.TrimSpace(string(data))
	switch {
	case strings.Contains(pointer, "/modules/"):
		return "submodule"
	case strings.Contains(pointer, "/worktrees/"):
		return "worktree"
	default:
		return "git-repo"
	}
}

// GitRemoteURL returns the origin remote URL for a repo dir, or "" if there is
// none / git is unavailable. Best-effort: a missing remote is normal for a
// fresh repo and not an error.
func GitRemoteURL(dir string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", dir, "config", "--get", "remote.origin.url")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// ValidateDir canonicalizes path (filepath.Abs + EvalSymlinks) and verifies it
// is an existing directory on the host, returning the absolute path, its git
// type (DetectType), and the origin remote URL (GitRemoteURL, "" for a plain
// folder or no remote). It errors when the path is missing, cannot be stat'd,
// or is not a directory.
func ValidateDir(path string) (abs, ptype, gitRemote string, err error) {
	abs, err = filepath.Abs(path)
	if err != nil {
		return "", "", "", err
	}
	if resolved, rerr := filepath.EvalSymlinks(abs); rerr == nil {
		abs = resolved
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", "", "", err
	}
	if !info.IsDir() {
		return "", "", "", errors.New("path is not a directory: " + abs)
	}

	ptype = DetectType(abs)
	if ptype != "folder" {
		gitRemote = GitRemoteURL(abs)
	}
	return abs, ptype, gitRemote, nil
}
