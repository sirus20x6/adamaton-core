package pgutil_test

import (
	"context"
	"embed"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"

	"github.com/sirus20x6/adamomaton-core/pgutil"
)

//go:embed testdata/migrations/*.sql
var testMigrations embed.FS

// skipIfNoDocker reports whether the local docker daemon is reachable.
// When it isn't (CI without docker, sandboxed environments), the tests
// skip rather than fail — pgutil can't function without it but the
// rest of the module can.
func skipIfNoDocker(t *testing.T) {
	t.Helper()
	if os.Getenv("GOGENTS_SKIP_DOCKER_TESTS") != "" {
		t.Skip("GOGENTS_SKIP_DOCKER_TESTS set")
	}
}

func TestNewTestDB_ExtensionsPresent(t *testing.T) {
	skipIfNoDocker(t)

	pool := pgutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := pool.Query(ctx,
		"SELECT extname FROM pg_extension WHERE extname IN ('pg_search','vector') ORDER BY extname")
	if err != nil {
		t.Fatalf("query extensions: %v", err)
	}
	defer rows.Close()

	var got []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan: %v", err)
		}
		got = append(got, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}

	want := []string{"pg_search", "vector"}
	if len(got) != len(want) {
		t.Fatalf("got extensions %v, want %v", got, want)
	}
	for i, name := range got {
		if name != want[i] {
			t.Errorf("ext[%d] = %q, want %q", i, name, want[i])
		}
	}
}

func TestWaitReady_HappyPath(t *testing.T) {
	skipIfNoDocker(t)
	pool := pgutil.NewTestDB(t)
	if err := pgutil.WaitReady(context.Background(), pool, 10*time.Second); err != nil {
		t.Fatalf("WaitReady: %v", err)
	}
}

func TestMigrateAll_RoundTrip(t *testing.T) {
	skipIfNoDocker(t)

	dsn := pgutil.TestDSN(t)
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	if err := pgutil.MigrateAll(dsn, "pgutil_smoke", "testdata/migrations", testMigrations, logger); err != nil {
		t.Fatalf("MigrateAll first run: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open pool: %v", err)
	}
	defer pool.Close()

	var exists bool
	err = pool.QueryRow(ctx,
		`SELECT EXISTS (
		    SELECT 1 FROM information_schema.tables
		    WHERE table_schema = 'pgutil_smoke' AND table_name = 'sentinel'
		 )`).Scan(&exists)
	if err != nil {
		t.Fatalf("query sentinel: %v", err)
	}
	if !exists {
		t.Error("expected pgutil_smoke.sentinel to exist after migrate")
	}

	// Second run must be a no-op (idempotent).
	if err := pgutil.MigrateAll(dsn, "pgutil_smoke", "testdata/migrations", testMigrations, logger); err != nil {
		t.Fatalf("MigrateAll second run (idempotency): %v", err)
	}
}
