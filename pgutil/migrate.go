package pgutil

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/golang-migrate/migrate/v4"
	pgxmigrate "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/sirupsen/logrus"
)

// MigrateAll applies the migrations rooted at sourcePath inside fsys
// to the database at dsn. Each store gets its own version table
// (schema_migrations_<schemaTag>) so they can be migrated and rolled
// back independently — phase 1a-1d land one schema at a time.
//
// fsys is expected to come from a //go:embed directive in the calling
// package; sourcePath is the directory inside that fs (typically
// "migrations").
//
// The migrations themselves are responsible for `CREATE SCHEMA IF NOT
// EXISTS <name>` plus any schema-qualified DDL. We don't pre-create
// the schema here so each migration file is self-describing.
func MigrateAll(dsn, schemaTag, sourcePath string, fsys fs.FS, logger *logrus.Logger) error {
	if dsn == "" {
		return errors.New("pgutil.MigrateAll: DSN required")
	}
	if schemaTag == "" {
		return errors.New("pgutil.MigrateAll: schemaTag required")
	}

	connConfig, err := pgx.ParseConfig(dsn)
	if err != nil {
		return fmt.Errorf("pgutil.MigrateAll: parse DSN: %w", err)
	}
	db := stdlib.OpenDB(*connConfig)
	defer db.Close()

	dbDriver, err := pgxmigrate.WithInstance(db, &pgxmigrate.Config{
		MigrationsTable: fmt.Sprintf("schema_migrations_%s", schemaTag),
	})
	if err != nil {
		return fmt.Errorf("pgutil.MigrateAll: db driver (%s): %w", schemaTag, err)
	}

	srcDriver, err := iofs.New(fsys, sourcePath)
	if err != nil {
		return fmt.Errorf("pgutil.MigrateAll: iofs source (%s): %w", sourcePath, err)
	}
	defer srcDriver.Close()

	m, err := migrate.NewWithInstance("iofs", srcDriver, "pgx5", dbDriver)
	if err != nil {
		return fmt.Errorf("pgutil.MigrateAll: build migrator: %w", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("pgutil.MigrateAll: up (%s): %w", schemaTag, err)
	}

	version, dirty, vErr := m.Version()
	if vErr != nil && !errors.Is(vErr, migrate.ErrNilVersion) {
		return fmt.Errorf("pgutil.MigrateAll: version (%s): %w", schemaTag, vErr)
	}
	if logger != nil {
		logger.WithFields(logrus.Fields{
			"schema":  schemaTag,
			"version": version,
			"dirty":   dirty,
		}).Info("migrations applied")
	}
	return nil
}
