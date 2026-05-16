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
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"

	"github.com/sirus20x6/adamomaton-core/metrics"
	"github.com/sirus20x6/adamomaton-core/pgutil"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// currentKeyVersion is the on-disk key version recorded with each new
// credential row. Bumped when the operator rotates the encryption key.
const currentKeyVersion = 1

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
	gcm  cipher.AEAD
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

// Process-wide AEAD cache. The encryption key is read from the environment
// exactly once per process: subsequent NewStore calls reuse the AEAD
// without re-reading the env var. This is what makes two-store deployments
// work — the first NewStore unsets CREDENTIAL_ENCRYPTION_KEY, so without
// caching the second NewStore would have nothing to read.
var (
	cipherOnce sync.Once
	cipherInst cipher.AEAD
	cipherErr  error
)

// loadCipher reads CREDENTIAL_ENCRYPTION_KEY (once per process), validates
// it, constructs the AEAD, zeroizes the key buffer, and unsets the env
// var.
//
// AES.NewCipher copies the key into its own internal state, so zeroizing
// the caller-side buffer after that point is safe and removes the key
// from the process's heap.
func loadCipher() (cipher.AEAD, error) {
	cipherOnce.Do(func() {
		keyStr := strings.TrimSpace(os.Getenv("CREDENTIAL_ENCRYPTION_KEY"))
		if keyStr == "" {
			cipherErr = errors.New("CREDENTIAL_ENCRYPTION_KEY is required (32 bytes, base64-encoded)")
			return
		}

		key, err := base64.StdEncoding.DecodeString(keyStr)
		if err != nil {
			cipherErr = errors.New("CREDENTIAL_ENCRYPTION_KEY must be valid base64")
			_ = os.Unsetenv("CREDENTIAL_ENCRYPTION_KEY")
			return
		}
		if len(key) != 32 {
			cipherErr = fmt.Errorf("CREDENTIAL_ENCRYPTION_KEY must decode to 32 bytes (got %d)", len(key))
			_ = os.Unsetenv("CREDENTIAL_ENCRYPTION_KEY")
			return
		}

		block, err := aes.NewCipher(key)
		// Zeroize the caller-side key buffer regardless of NewCipher's
		// outcome. aes.NewCipher copies the key internally on success,
		// so this is safe.
		for i := range key {
			key[i] = 0
		}
		// Unset immediately so subsequent process inspection
		// (/proc/<pid>/environ, crash dumps, log scrubbers that print
		// env) cannot recover the key.
		_ = os.Unsetenv("CREDENTIAL_ENCRYPTION_KEY")
		if err != nil {
			cipherErr = err
			return
		}

		cipherInst, cipherErr = cipher.NewGCM(block)
	})
	return cipherInst, cipherErr
}

// ResetCipherCacheForTest is exported for use by external test packages.
// Do not call from production code.
//
// The credential store reads CREDENTIAL_ENCRYPTION_KEY exactly once per
// process (via sync.Once) and then unsets the env var. Tests that need
// to validate a fresh initialization path — missing key, malformed key,
// wrong length, or a different key per test — must reset the
// package-level cache before installing a new env value, otherwise
// loadCipher will return the previously cached AEAD/error and ignore
// the new key entirely.
func ResetCipherCacheForTest() {
	cipherOnce = sync.Once{}
	cipherInst = nil
	cipherErr = nil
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
	gcm, err := loadCipher()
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

	return &Store{pool: pool, gcm: gcm, logger: logger}, nil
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

// encrypt seals plaintext with a fresh random nonce and the supplied
// AAD, and returns the base64-encoded (nonce || ciphertext || tag) blob.
//
// AES-GCM has a per-key safety limit of ~2^32 messages before
// nonce-collision probability becomes non-negligible. A credential vault
// is nowhere near that regime, so we do not enforce a counter; if you
// reuse this store at very high write rates, rotate the key well below
// 2^32 writes.
func (s *Store) encrypt(plaintext, additional []byte) (string, error) {
	nonce := make([]byte, s.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := s.gcm.Seal(nonce, nonce, plaintext, additional)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decrypt opens the base64 blob produced by encrypt with the same AAD.
// All failures collapse into ErrCredentialUnavailable so error messages
// do not leak which step (base64 decode, length check, AEAD tag) failed.
func (s *Store) decrypt(encoded string, additional []byte) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, ErrCredentialUnavailable
	}
	nonceSize := s.gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, ErrCredentialUnavailable
	}
	plaintext, err := s.gcm.Open(nil, data[:nonceSize], data[nonceSize:], additional)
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
		currentKeyVersion, currentCipherSuite,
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
		encrypted, currentKeyVersion, currentCipherSuite, time.Now().UTC(), id)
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

	// TODO(key-rotation): we read key_version here and assert it equals
	// currentKeyVersion. When key rotation lands, this read becomes the
	// dispatch point for selecting the correct AEAD from a versioned
	// key ring; a credential encrypted under v1 would be decrypted with
	// the v1 key even after the active key has been bumped to v2.
	// Until then, a row with an unexpected key_version is treated as
	// unavailable rather than silently attempted with the current key
	// (which would either decrypt-correctly-by-coincidence or surface a
	// misleading error).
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

	if keyVersion != currentKeyVersion {
		// This row was encrypted under a different key version. It's
		// not an active-tampering signal — the data is intact, just
		// encrypted with the wrong key from this process's point of
		// view (e.g. mid-rotation or a rotation that left rows behind).
		// Emit a distinct "version_skew" result label so operators can
		// tell the rotation case apart from the genuine "fail" case
		// (AAD/tag/base64).
		metrics.CredentialDecrypt.WithLabelValues("version_skew").Inc()
		s.loggerOrDefault().WithFields(logrus.Fields{
			"cred_id":         id,
			"row_key_version": keyVersion,
			"current_key_ver": currentKeyVersion,
		}).Warn("credential decrypt failed: key version mismatch")
		return nil, "", ErrCredentialUnavailable
	}

	plaintext, err := s.decrypt(encrypted, aad(c.ID, c.Name, c.Type))
	if err != nil {
		// Crypto detail is intentionally NOT included: the err returned
		// by s.decrypt is already collapsed to ErrCredentialUnavailable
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

// Close releases the underlying pool.
func (s *Store) Close() error {
	if s.pool != nil {
		s.pool.Close()
	}
	return nil
}
