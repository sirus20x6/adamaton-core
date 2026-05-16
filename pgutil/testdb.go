package pgutil

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestImage is the container image used for the shared test postgres.
// paradedb/paradedb bundles pg_search AND pgvector, so the same image
// satisfies every store's extension requirement.
const TestImage = "paradedb/paradedb:latest"

const (
	testUser    = "postgres"
	testPass    = "test"
	testAdminDB = "postgres"
)

var (
	sharedOnce sync.Once
	sharedErr  error
	shared     *sharedContainer
)

type sharedContainer struct {
	container testcontainers.Container
	host      string
	port      string
	admin     *pgxpool.Pool
}

func (s *sharedContainer) dsn(dbname string) string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		testUser, testPass, s.host, s.port, dbname,
	)
}

// NewTestDB starts (or reuses) a shared paradedb container, creates a
// fresh database named after the test, installs pg_search and vector
// extensions, and returns a pool against that database. The database
// is dropped and the pool closed on t.Cleanup.
//
// The container itself is process-shared and killed by testcontainers'
// Ryuk reaper when the test binary exits.
func NewTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	sc := mustShared(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	dbName := uniqueDBName(t.Name())
	if _, err := sc.admin.Exec(ctx, fmt.Sprintf(`CREATE DATABASE %q`, dbName)); err != nil {
		t.Fatalf("pgutil.NewTestDB: create db %q: %v", dbName, err)
	}

	pool, err := pgxpool.New(ctx, sc.dsn(dbName))
	if err != nil {
		_, _ = sc.admin.Exec(ctx, fmt.Sprintf(`DROP DATABASE %q WITH (FORCE)`, dbName))
		t.Fatalf("pgutil.NewTestDB: open pool: %v", err)
	}

	for _, ext := range RequiredExtensions {
		if _, err := pool.Exec(ctx, fmt.Sprintf(`CREATE EXTENSION IF NOT EXISTS %q`, ext)); err != nil {
			pool.Close()
			_, _ = sc.admin.Exec(ctx, fmt.Sprintf(`DROP DATABASE %q WITH (FORCE)`, dbName))
			t.Fatalf("pgutil.NewTestDB: create extension %s: %v", ext, err)
		}
	}

	t.Cleanup(func() {
		pool.Close()
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		_, _ = sc.admin.Exec(shutdownCtx, fmt.Sprintf(`DROP DATABASE %q WITH (FORCE)`, dbName))
	})
	return pool
}

// TestDSN returns the DSN for a NewTestDB-created database without
// opening a pool. Useful when the caller needs to hand a DSN to
// MigrateAll (which opens its own connection internally).
func TestDSN(t *testing.T) string {
	t.Helper()
	sc := mustShared(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	dbName := uniqueDBName(t.Name())
	if _, err := sc.admin.Exec(ctx, fmt.Sprintf(`CREATE DATABASE %q`, dbName)); err != nil {
		t.Fatalf("pgutil.TestDSN: create db %q: %v", dbName, err)
	}
	t.Cleanup(func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		_, _ = sc.admin.Exec(shutdownCtx, fmt.Sprintf(`DROP DATABASE %q WITH (FORCE)`, dbName))
	})
	// Extensions still need creating against the new DB.
	pool, err := pgxpool.New(ctx, sc.dsn(dbName))
	if err != nil {
		t.Fatalf("pgutil.TestDSN: ext pool: %v", err)
	}
	defer pool.Close()
	for _, ext := range RequiredExtensions {
		if _, err := pool.Exec(ctx, fmt.Sprintf(`CREATE EXTENSION IF NOT EXISTS %q`, ext)); err != nil {
			t.Fatalf("pgutil.TestDSN: create extension %s: %v", ext, err)
		}
	}
	return sc.dsn(dbName)
}

func mustShared(t *testing.T) *sharedContainer {
	t.Helper()
	sharedOnce.Do(func() {
		shared, sharedErr = startShared()
	})
	if sharedErr != nil {
		t.Fatalf("pgutil: shared container start failed: %v", sharedErr)
	}
	return shared
}

func startShared() (*sharedContainer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	container, err := postgres.Run(ctx, TestImage,
		postgres.WithDatabase(testAdminDB),
		postgres.WithUsername(testUser),
		postgres.WithPassword(testPass),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(90*time.Second),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("run paradedb: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, fmt.Errorf("host: %w", err)
	}
	mappedPort, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		return nil, fmt.Errorf("port: %w", err)
	}

	sc := &sharedContainer{
		container: container,
		host:      host,
		port:      mappedPort.Port(),
	}
	pool, err := pgxpool.New(ctx, sc.dsn(testAdminDB))
	if err != nil {
		return nil, fmt.Errorf("admin pool: %w", err)
	}
	sc.admin = pool
	return sc, nil
}

var dbNameSanitizer = regexp.MustCompile(`[^a-zA-Z0-9_]+`)

func uniqueDBName(testName string) string {
	clean := strings.ToLower(dbNameSanitizer.ReplaceAllString(testName, "_"))
	if len(clean) > 40 {
		clean = clean[:40]
	}
	return fmt.Sprintf("t_%s_%d", clean, time.Now().UnixNano())
}
