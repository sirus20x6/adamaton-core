// Package credentialstore provides an encrypted Postgres-backed credential
// store.
//
// Credentials are stored as opaque ciphertext (AES-256-GCM) with the row's
// identity bound into the AAD so an attacker with DB-write access cannot
// swap ciphertext columns between rows.
//
// The encryption key is supplied via the CREDENTIAL_ENCRYPTION_KEY
// environment variable as a base64-encoded 32-byte value. There is
// intentionally no "ephemeral key" fallback: a misconfigured production
// must fail loudly rather than silently mint a transient key that
// decrypts nothing on restart.
//
// See THREAT_MODEL.md for what the postgres backing changes (and what it
// doesn't) compared with the previous sqlite implementation.
package credentialstore

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"

	"github.com/sirus20x6/adamaton-core/metrics"
	"github.com/sirus20x6/adamaton-core/pgutil"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// defaultKeyVersion is the key version assumed when the operator does not
// set CREDENTIAL_ENCRYPTION_KEY_VERSION. The original (pre-rotation) schema
// hard-coded version 1, so a deployment that never rotates keeps writing
// version 1 and this stays backward-compatible.
const defaultKeyVersion = 1

// currentCipherSuite is the on-disk cipher identifier recorded with each
// new credential row. Currently only AES-256-GCM is implemented.
const currentCipherSuite = "aes-256-gcm"

// queryTimeout bounds every store call so a misbehaving postgres cannot
// hold a caller indefinitely.
const queryTimeout = 30 * time.Second

// ErrCredentialUnavailable is returned by GetDecrypted when the credential
// row exists but cannot be decrypted (key rotation, AAD mismatch, tag
// mismatch, base64 decode failure, etc.). Callers should treat this as
// equivalent to "missing" for end-user error messages but log internally
// for security monitoring. Use errors.Is to test.
//
// Missing-row vs decrypt-failed contract:
//   - Missing row: errors.Is(err, sql.ErrNoRows)
//   - Decrypt failed (any reason): errors.Is(err, ErrCredentialUnavailable)
//
// The sql.ErrNoRows half of that contract is preserved across the
// postgres migration: pgx.ErrNoRows is translated to sql.ErrNoRows at the
// boundary so existing callers continue to work unchanged.
//
// We deliberately do not differentiate between "ciphertext too short",
// "AAD mismatch", "tag mismatch", etc. — those distinctions are useful
// only to an attacker probing the store.
var ErrCredentialUnavailable = errors.New("credential unavailable")

// Credential is a stored credential's metadata. The encrypted payload is
// never returned to the frontend or surfaced through this struct.
type Credential struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"` // e.g. "apiKey", "oauth2", "basic"
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Store manages encrypted credential persistence.
type Store struct {
	pool *pgxpool.Pool
	mu   sync.RWMutex
	// ring is the versioned AEAD key ring. New rows are encrypted under
	// writeVersion's AEAD; any row whose key_version is present in the ring
	// can be decrypted. This is what makes a key rotation a two-phase
	// operation: stand up the new key as writeVersion while keeping the old
	// key in the ring for decrypt-only, re-encrypt existing rows via
	// RotateTo, then retire the old key from the ring.
	ring keyRing
	// writeVersion is the key version stamped onto every newly written or
	// updated row. It MUST exist in ring.
	writeVersion int
	// logger is used for operator-facing diagnostics (decrypt failures, CRUD
	// audit). It is NEVER used to log decrypted values, only credential IDs
	// and metadata. Defaults to logrus.StandardLogger() when nil — see
	// loggerOrDefault.
	logger *logrus.Logger
}

// loggerOrDefault returns s.logger if set, otherwise logrus.StandardLogger().
// Callers should use this instead of touching s.logger directly so that a
// Store constructed via the legacy NewStore (no logger) still gets reasonable
// output rather than panicking on a nil pointer.
func (s *Store) loggerOrDefault() *logrus.Logger {
	if s.logger != nil {
		return s.logger
	}
	return logrus.StandardLogger()
}

// SetLogger installs an explicit logger on an existing Store. This is the
// backward-compatible alternative to NewStoreWithLogger: code paths that
// already constructed a Store via NewStore can attach their logger after
// the fact without changing call sites that don't care.
func (s *Store) SetLogger(l *logrus.Logger) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.logger = l
}

// keyRing maps an on-disk key_version to the AEAD that encrypts/decrypts
// rows stamped with that version. A credential written under version V can
// only be decrypted if V is present in the ring, so an operator mid-rotation
// keeps BOTH the old and new key in the ring until every row has been
// re-encrypted to the new version.
type keyRing map[int]cipher.AEAD

// Process-wide key-ring cache. The keys are read from the environment
// exactly once per process: subsequent NewStore calls reuse the ring
// without re-reading the env vars. This is what makes two-store deployments
// work — the first NewStore unsets the key env vars, so without caching the
// second NewStore would have nothing to read.
var (
	ringOnce         sync.Once
	ringInst         keyRing
	ringWriteVersion int
	ringErr          error
)

// envCurrentKey is the active write key. Its version is envKeyVersion
// (default 1). REQUIRED.
const envCurrentKey = "CREDENTIAL_ENCRYPTION_KEY"

// envKeyVersion is the version stamped onto rows written with envCurrentKey.
// Optional; defaults to defaultKeyVersion (1). Bumped by the operator when a
// new key is promoted to the write key during rotation.
const envKeyVersion = "CREDENTIAL_ENCRYPTION_KEY_VERSION"

// envOldKeys carries decrypt-only keys for prior versions during a rotation,
// as a JSON object of {"<version>": "<base64-32-byte-key>"}. Optional. A
// version listed here that collides with envKeyVersion is an error — the
// write key must be unambiguous.
const envOldKeys = "CREDENTIAL_ENCRYPTION_KEYS_OLD"

// envAllowInsecureKey opts a process into accepting the all-zeros key.
// Dev-only escape hatch: the guard exists because an all-zeros key makes
// every stored credential trivially decryptable, and the historical dev
// config shipped exactly that value.
const envAllowInsecureKey = "CREDENTIAL_ALLOW_INSECURE_KEY"

// decodeAEADKey decodes a base64 32-byte key string into an AES-256-GCM
// AEAD, zeroizing the decoded key buffer afterwards (aes.NewCipher copies
// the key into its own state, so the caller-side buffer can be wiped).
func decodeAEADKey(envName, keyStr string) (cipher.AEAD, error) {
	keyStr = strings.TrimSpace(keyStr)
	key, err := base64.StdEncoding.DecodeString(keyStr)
	if err != nil {
		return nil, fmt.Errorf("%s must be valid base64", envName)
	}
	if len(key) != 32 {
		for i := range key {
			key[i] = 0
		}
		// 64 hex chars happen to be valid base64 and decode to 48 bytes —
		// the exact shape `openssl rand -hex 32` produces, which older docs
		// recommended. Name the mistake instead of just reporting a length.
		if len(keyStr) == 64 && isHexString(keyStr) {
			return nil, fmt.Errorf("%s looks hex-encoded (64 hex chars); the store needs base64 — generate with: openssl rand -base64 32", envName)
		}
		return nil, fmt.Errorf("%s must decode to 32 bytes (got %d)", envName, len(key))
	}
	if allZero(key) && os.Getenv(envAllowInsecureKey) != "1" {
		return nil, fmt.Errorf("%s is the all-zeros key, which makes every stored credential trivially decryptable; generate a real key (openssl rand -base64 32) or set %s=1 for throwaway dev data", envName, envAllowInsecureKey)
	}
	block, err := aes.NewCipher(key)
	for i := range key {
		key[i] = 0
	}
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// allZero reports whether every byte of b is zero.
func allZero(b []byte) bool {
	for _, c := range b {
		if c != 0 {
			return false
		}
	}
	return true
}

// isHexString reports whether s consists only of hex digits.
func isHexString(s string) bool {
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f', r >= 'A' && r <= 'F':
		default:
			return false
		}
	}
	return s != ""
}

// loadKeyRing reads CREDENTIAL_ENCRYPTION_KEY (+ optional version and
// old-key env vars) once per process, builds the versioned AEAD ring,
// determines the write version, and unsets every key env var so they can't
// be recovered from /proc/<pid>/environ or a crash dump.
func loadKeyRing() (keyRing, int, error) {
	ringOnce.Do(func() {
		// Snapshot then unset every key env var up front so an early return
		// on error still scrubs them.
		curStr := strings.TrimSpace(os.Getenv(envCurrentKey))
		verStr := strings.TrimSpace(os.Getenv(envKeyVersion))
		oldStr := strings.TrimSpace(os.Getenv(envOldKeys))
		_ = os.Unsetenv(envCurrentKey)
		_ = os.Unsetenv(envKeyVersion)
		_ = os.Unsetenv(envOldKeys)

		if curStr == "" {
			ringErr = fmt.Errorf("%s is required (32 bytes, base64-encoded)", envCurrentKey)
			return
		}

		writeVersion := defaultKeyVersion
		if verStr != "" {
			v, err := strconv.Atoi(verStr)
			if err != nil || v < 1 {
				ringErr = fmt.Errorf("%s must be a positive integer (got %q)", envKeyVersion, verStr)
				return
			}
			writeVersion = v
		}

		ring := make(keyRing)

		// Decrypt-only old keys first, so a write-version collision below is
		// reported clearly.
		if oldStr != "" {
			var raw map[string]string
			if err := json.Unmarshal([]byte(oldStr), &raw); err != nil {
				ringErr = fmt.Errorf("%s must be a JSON object of {\"version\":\"base64key\"}: %w", envOldKeys, err)
				return
			}
			for vStr, keyB64 := range raw {
				v, err := strconv.Atoi(vStr)
				if err != nil || v < 1 {
					ringErr = fmt.Errorf("%s has invalid version key %q", envOldKeys, vStr)
					return
				}
				if v == writeVersion {
					ringErr = fmt.Errorf("%s version %d collides with the write key version; the write key must come from %s only", envOldKeys, v, envCurrentKey)
					return
				}
				aead, err := decodeAEADKey(envOldKeys+"["+vStr+"]", keyB64)
				if err != nil {
					ringErr = err
					return
				}
				ring[v] = aead
			}
		}

		aead, err := decodeAEADKey(envCurrentKey, curStr)
		if err != nil {
			ringErr = err
			return
		}
		ring[writeVersion] = aead

		ringInst = ring
		ringWriteVersion = writeVersion
	})
	return ringInst, ringWriteVersion, ringErr
}

// ResetCipherCacheForTest is exported for use by external test packages.
// Do not call from production code.
//
// The credential store reads the key env vars exactly once per process
// (via sync.Once) and then unsets them. Tests that need to validate a fresh
// initialization path — missing key, malformed key, wrong length, a
// different key per test, or a different key-ring configuration — must reset
// the package-level cache before installing new env values, otherwise
// loadKeyRing will return the previously cached ring and ignore the new
// environment entirely.
func ResetCipherCacheForTest() {
	ringOnce = sync.Once{}
	ringInst = nil
	ringWriteVersion = 0
	ringErr = nil
}

// NewStore opens a credential store at the given postgres DSN. The
// encryption key MUST be supplied via the CREDENTIAL_ENCRYPTION_KEY
// environment variable as 32 bytes of base64-encoded data. The variable
// is unset after read so it does not leak via /proc/<pid>/environ or
// accidental log dumps. The decoded AEAD is cached process-wide via
// sync.Once, so a second NewStore call in the same process (e.g. a
// multi-tenant deployment opening two databases) reuses the same key
// rather than failing with "CREDENTIAL_ENCRYPTION_KEY required".
//
// Filesystem hardening that used to live here (chmod 0600 on the sqlite
// file + WAL/SHM sidecars, secure_delete pragma) is now the postgres
// operator's responsibility — role/grants and disk encryption replace
// the per-file ACL. See THREAT_MODEL.md for the new ceiling.
func NewStore(dsn string) (*Store, error) {
	return NewStoreWithLogger(dsn, nil)
}

// NewStoreWithLogger is the logger-aware constructor. Pass nil to fall
// back to logrus.StandardLogger(). Crypto and schema behavior are
// IDENTICAL to NewStore — this constructor only differs in that it lets
// a caller plumb a service-scoped logger (e.g. one with structured
// fields like "service":"apiserver") through to the credential store's
// diagnostics.
func NewStoreWithLogger(dsn string, logger *logrus.Logger) (*Store, error) {
	if dsn == "" {
		return nil, errors.New("credentialstore.NewStoreWithLogger: DSN required")
	}
	ring, writeVersion, err := loadKeyRing()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgutil.Open(ctx, pgutil.Config{DSN: dsn, Logger: logger})
	if err != nil {
		return nil, fmt.Errorf("credentialstore.NewStoreWithLogger: open pool: %w", err)
	}
	if err := pgutil.MigrateAll(dsn, "credentialstore", "migrations", migrationsFS, logger); err != nil {
		pool.Close()
		return nil, fmt.Errorf("credentialstore.NewStoreWithLogger: migrate: %w", err)
	}

	return &Store{pool: pool, ring: ring, writeVersion: writeVersion, logger: logger}, nil
}

// aad builds the additional-authenticated-data buffer for a credential
// row. Binding (id, name, type) into the AEAD prevents an attacker with
// DB-write access from swapping the encrypted_data column between rows:
// decryption with a swapped row's AAD will fail tag verification.
//
// We use length-prefixed encoding rather than `id|name|type` because
// `name` and `type` are caller-controlled. With `|` as separator,
// (name="foo|bar", type="baz") and (name="foo", type="bar|baz") would
// produce identical AADs and let an attacker mount a confusion attack.
// Big-endian uint32 length prefixes are unambiguous: each component's
// bytes are preceded by its length, so no string concatenation can
// collide.
func aad(id, name, credType string) []byte {
	var buf bytes.Buffer
	for _, s := range []string{id, name, credType} {
		var lenBuf [4]byte
		binary.BigEndian.PutUint32(lenBuf[:], uint32(len(s)))
		buf.Write(lenBuf[:])
		buf.WriteString(s)
	}
	return buf.Bytes()
}

// aeadFor returns the AEAD for the given key version from the ring, or
// false if no key for that version is loaded.
func (s *Store) aeadFor(version int) (cipher.AEAD, bool) {
	aead, ok := s.ring[version]
	return aead, ok
}

// encrypt seals plaintext with a fresh random nonce and the supplied AAD
// under the store's current write-version key, returning the base64-encoded
// (nonce || ciphertext || tag) blob. The caller persists s.writeVersion in
// the row's key_version column alongside this blob.
//
// AES-GCM has a per-key safety limit of ~2^32 messages before
// nonce-collision probability becomes non-negligible. A credential vault
// is nowhere near that regime, so we do not enforce a counter; if you
// reuse this store at very high write rates, rotate the key well below
// 2^32 writes.
func (s *Store) encrypt(plaintext, additional []byte) (string, error) {
	gcm, ok := s.aeadFor(s.writeVersion)
	if !ok {
		// Should be impossible: loadKeyRing guarantees writeVersion is in
		// the ring. Guard anyway so a future refactor can't silently write
		// undecryptable rows.
		return "", fmt.Errorf("credentialstore: no key for write version %d", s.writeVersion)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, plaintext, additional)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decryptVersion opens the base64 blob produced by encrypt with the same
// AAD, using the key for the supplied key version. All failures collapse
// into ErrCredentialUnavailable so error messages do not leak which step
// (unknown version, base64 decode, length check, AEAD tag) failed.
func (s *Store) decryptVersion(encoded string, version int, additional []byte) ([]byte, error) {
	gcm, ok := s.aeadFor(version)
	if !ok {
		// No key loaded for this row's version — treat as unavailable. This
		// is the "rotated past and retired the old key" case, distinct from
		// a tamper.
		return nil, ErrCredentialUnavailable
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, ErrCredentialUnavailable
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, ErrCredentialUnavailable
	}
	plaintext, err := gcm.Open(nil, data[:nonceSize], data[nonceSize:], additional)
	if err != nil {
		return nil, ErrCredentialUnavailable
	}
	return plaintext, nil
}

// Create stores a new credential. The dataJSON payload is opaque to the
// store — callers are responsible for any structure (JSON, key=value,
// raw token). Returns an error if a credential with the same name
// already exists (UNIQUE(name) enforced at the schema level).
func (s *Store) Create(name, credType, dataJSON string) (*Credential, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	now := time.Now().UTC()
	cred := &Credential{
		ID:        uuid.New().String(),
		Name:      name,
		Type:      credType,
		CreatedAt: now,
		UpdatedAt: now,
	}

	encrypted, err := s.encrypt([]byte(dataJSON), aad(cred.ID, cred.Name, cred.Type))
	if err != nil {
		return nil, fmt.Errorf("encrypt: %w", err)
	}

	if _, err := s.pool.Exec(ctx, `
		INSERT INTO creds.credentials
			(id, name, type, encrypted_data, key_version, cipher_suite, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		cred.ID, cred.Name, cred.Type, encrypted,
		s.writeVersion, currentCipherSuite,
		now, now,
	); err != nil {
		return nil, err
	}

	// Audit only the credential ID and type — never the decrypted payload.
	// "name" is operator-supplied metadata so it's safe to log; the
	// secret is in encrypted_data which we never touch on the log path.
	s.loggerOrDefault().WithFields(logrus.Fields{
		"cred_id":   cred.ID,
		"cred_type": cred.Type,
	}).Info("credential created")
	return cred, nil
}

// Update re-encrypts a credential's payload with a fresh nonce and bumps
// updated_at. The (id, name, type) tuple stays the same so the existing
// AAD continues to bind ciphertext to the row.
func (s *Store) Update(id, dataJSON string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	var name, credType string
	if err := s.pool.QueryRow(ctx,
		`SELECT name, type FROM creds.credentials WHERE id = $1`, id).
		Scan(&name, &credType); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("credential not found: %s", id)
		}
		return err
	}

	encrypted, err := s.encrypt([]byte(dataJSON), aad(id, name, credType))
	if err != nil {
		return fmt.Errorf("encrypt: %w", err)
	}

	ct, err := s.pool.Exec(ctx, `
		UPDATE creds.credentials SET
			encrypted_data = $1,
			key_version    = $2,
			cipher_suite   = $3,
			updated_at     = $4
		WHERE id = $5`,
		encrypted, s.writeVersion, currentCipherSuite, time.Now().UTC(), id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("credential not found: %s", id)
	}
	s.loggerOrDefault().WithField("cred_id", id).Info("credential updated")
	return nil
}

// List returns all credentials' metadata. Encrypted payloads are never
// touched on this path.
func (s *Store) List() ([]Credential, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	rows, err := s.pool.Query(ctx, `
		SELECT id, name, type, created_at, updated_at
		FROM creds.credentials ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var creds []Credential
	for rows.Next() {
		var c Credential
		if err := rows.Scan(&c.ID, &c.Name, &c.Type, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.CreatedAt = c.CreatedAt.UTC()
		c.UpdatedAt = c.UpdatedAt.UTC()
		creds = append(creds, c)
	}
	return creds, rows.Err()
}

// GetDecrypted returns the credential metadata along with the decrypted
// plaintext payload as a string. Callers are responsible for parsing the
// payload (e.g. json.Unmarshal) — the store treats it as opaque bytes.
//
// Error contract:
//   - Missing row: returns sql.ErrNoRows (use errors.Is). The underlying
//     pgx.ErrNoRows is translated to sql.ErrNoRows at the boundary to
//     preserve the contract callers had under the sqlite implementation.
//   - Decrypt failure (tampered ciphertext, AAD mismatch, wrong key,
//     key version skew): returns ErrCredentialUnavailable (use
//     errors.Is).
func (s *Store) GetDecrypted(id string) (*Credential, string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	// The row's key_version selects which AEAD from the versioned key ring
	// decrypts it. A credential encrypted under v1 is decrypted with the v1
	// key even after the active write key has been promoted to v2 — as long
	// as the v1 key is still present in the ring (operators keep it there,
	// via CREDENTIAL_ENCRYPTION_KEYS_OLD, until every row has been
	// re-encrypted to the new version with RotateTo). A row whose version is
	// NOT in the ring (the old key was retired before its rows were rotated)
	// is reported as version_skew rather than a tamper.
	var (
		c          Credential
		encrypted  string
		keyVersion int
	)
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, type, encrypted_data, key_version, created_at, updated_at
		FROM creds.credentials WHERE id = $1`, id).
		Scan(&c.ID, &c.Name, &c.Type, &encrypted, &keyVersion, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		// Translate pgx.ErrNoRows to sql.ErrNoRows so callers that did
		// errors.Is(err, sql.ErrNoRows) under the sqlite implementation
		// continue to work unchanged. Real decrypt-side trouble (key
		// mismatch, tampered ciphertext, AAD) is surfaced separately
		// below.
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", sql.ErrNoRows
		}
		return nil, "", err
	}
	c.CreatedAt = c.CreatedAt.UTC()
	c.UpdatedAt = c.UpdatedAt.UTC()

	if _, ok := s.aeadFor(keyVersion); !ok {
		// No key loaded for this row's version. The data is intact, just
		// encrypted under a key this process doesn't hold (e.g. the old key
		// was retired before its rows were re-encrypted). Emit a distinct
		// "version_skew" result label so operators can tell the rotation
		// case apart from the genuine "fail" case (AAD/tag/base64).
		metrics.CredentialDecrypt.WithLabelValues("version_skew").Inc()
		s.loggerOrDefault().WithFields(logrus.Fields{
			"cred_id":         id,
			"row_key_version": keyVersion,
			"write_key_ver":   s.writeVersion,
		}).Warn("credential decrypt failed: no key for row's key version")
		return nil, "", ErrCredentialUnavailable
	}

	plaintext, err := s.decryptVersion(encrypted, keyVersion, aad(c.ID, c.Name, c.Type))
	if err != nil {
		// Crypto detail is intentionally NOT included: the err returned
		// by s.decryptVersion is already collapsed to ErrCredentialUnavailable
		// so it would not reveal which step failed even if we logged
		// it. Operators who need to debug a real production issue have
		// the cred_id and the metric counter to work with.
		metrics.CredentialDecrypt.WithLabelValues("fail").Inc()
		s.loggerOrDefault().WithField("cred_id", id).Warn("credential decrypt failed")
		return nil, "", ErrCredentialUnavailable
	}
	metrics.CredentialDecrypt.WithLabelValues("ok").Inc()
	s.loggerOrDefault().WithField("cred_id", id).Debug("credential decrypted")
	return &c, string(plaintext), nil
}

// Delete removes a credential.
//
// NOTE: Postgres does not overwrite the dead-tuple bytes the way
// sqlite's PRAGMA secure_delete=ON did. The deleted row remains in the
// heap page (and WAL) until VACUUM and WAL archival reclaim them. See
// THREAT_MODEL.md for the residual on-disk-exposure caveat and the
// recommended mitigation (LUKS at rest + role isolation + DEK rotation).
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	ct, err := s.pool.Exec(ctx, `DELETE FROM creds.credentials WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("credential not found: %s", id)
	}
	s.loggerOrDefault().WithField("cred_id", id).Info("credential deleted")
	return nil
}

// WriteVersion reports the key version newly written/updated rows are
// stamped with. Operators use it to confirm a rotation promoted the new key
// before calling RotateRows.
func (s *Store) WriteVersion() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.writeVersion
}

// RotateRows re-encrypts every credential whose key_version differs from the
// store's current write version, decrypting each with its original key (from
// the ring) and re-sealing it under the write key. This is phase 2 of a key
// rotation: after promoting the new key to the write version (with the old
// key kept in CREDENTIAL_ENCRYPTION_KEYS_OLD for decrypt), call RotateRows to
// migrate existing ciphertext forward; once it returns with no remaining
// stragglers the operator can retire the old key from the ring.
//
// It returns the number of rows re-encrypted. A row whose original key is no
// longer in the ring is skipped and reported via the error (rotation cannot
// re-encrypt what it cannot decrypt) — the successfully rotated rows are
// still committed. The AAD is unchanged by rotation since (id, name, type)
// don't change, so the re-seal binds to the same row identity.
func (s *Store) RotateRows() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	rows, err := s.pool.Query(ctx, `
		SELECT id, name, type, encrypted_data, key_version
		FROM creds.credentials
		WHERE key_version <> $1`, s.writeVersion)
	if err != nil {
		return 0, err
	}

	type pending struct {
		id, name, credType string
		plaintext          []byte
	}
	var (
		toRewrite []pending
		skipped   []string
	)
	for rows.Next() {
		var (
			id, name, credType, encrypted string
			keyVersion                    int
		)
		if err := rows.Scan(&id, &name, &credType, &encrypted, &keyVersion); err != nil {
			rows.Close()
			return 0, err
		}
		plaintext, derr := s.decryptVersion(encrypted, keyVersion, aad(id, name, credType))
		if derr != nil {
			// Original key not in the ring (or tampered) — cannot rotate.
			skipped = append(skipped, id)
			continue
		}
		toRewrite = append(toRewrite, pending{id: id, name: name, credType: credType, plaintext: plaintext})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	rotated := 0
	for _, p := range toRewrite {
		reEnc, eerr := s.encrypt(p.plaintext, aad(p.id, p.name, p.credType))
		// Wipe the plaintext as soon as we've re-sealed it.
		for i := range p.plaintext {
			p.plaintext[i] = 0
		}
		if eerr != nil {
			return rotated, fmt.Errorf("credentialstore.RotateRows: re-encrypt %s: %w", p.id, eerr)
		}
		ct, uerr := s.pool.Exec(ctx, `
			UPDATE creds.credentials
			SET encrypted_data = $1, key_version = $2, cipher_suite = $3, updated_at = $4
			WHERE id = $5`,
			reEnc, s.writeVersion, currentCipherSuite, time.Now().UTC(), p.id)
		if uerr != nil {
			return rotated, fmt.Errorf("credentialstore.RotateRows: update %s: %w", p.id, uerr)
		}
		if ct.RowsAffected() == 1 {
			rotated++
		}
	}

	s.loggerOrDefault().WithFields(logrus.Fields{
		"rotated":       rotated,
		"skipped":       len(skipped),
		"write_version": s.writeVersion,
	}).Info("credential key rotation pass complete")

	if len(skipped) > 0 {
		return rotated, fmt.Errorf("credentialstore.RotateRows: %d row(s) could not be decrypted (key missing from ring); rotated %d", len(skipped), rotated)
	}
	return rotated, nil
}

// Close releases the underlying pool.
func (s *Store) Close() error {
	if s.pool != nil {
		s.pool.Close()
	}
	return nil
}
