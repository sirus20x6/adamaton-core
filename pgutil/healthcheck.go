package pgutil

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// RequiredExtensions are the postgres extensions every gogents pool
// expects to find available. Phase 0 ships pg_search (paradedb) and
// pgvector; both are bundled in the paradedb/paradedb container image.
var RequiredExtensions = []string{"pg_search", "vector"}

// WaitReady blocks until the pool can serve queries AND the required
// extensions are installed. It re-probes on a fixed interval until the
// timeout fires. Returns the first definitive failure (missing ext) or
// context error.
func WaitReady(ctx context.Context, pool *pgxpool.Pool, timeout time.Duration) error {
	deadline, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		if err := probe(deadline, pool); err == nil {
			return nil
		} else if errors.Is(err, errExtensionMissing) {
			return err
		}
		select {
		case <-deadline.Done():
			return fmt.Errorf("pgutil.WaitReady: timed out after %s: %w", timeout, deadline.Err())
		case <-ticker.C:
		}
	}
}

var errExtensionMissing = errors.New("required extension missing")

func probe(ctx context.Context, pool *pgxpool.Pool) error {
	var one int
	if err := pool.QueryRow(ctx, "SELECT 1").Scan(&one); err != nil {
		return err
	}
	rows, err := pool.Query(ctx,
		"SELECT extname FROM pg_extension WHERE extname = ANY($1::text[])",
		RequiredExtensions)
	if err != nil {
		return err
	}
	defer rows.Close()

	found := make(map[string]bool, len(RequiredExtensions))
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		found[name] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, ext := range RequiredExtensions {
		if !found[ext] {
			return fmt.Errorf("%w: %s (run CREATE EXTENSION in init.sql)", errExtensionMissing, ext)
		}
	}
	return nil
}
