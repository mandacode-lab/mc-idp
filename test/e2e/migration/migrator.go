package migration

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

// Migrator handles database migrations
type Migrator struct {
	connString string
}

// NewMigrator creates a new migrator
func NewMigrator(host, port, database, user, password string) *Migrator {
	return &Migrator{
		connString: fmt.Sprintf("host=%s port=%s dbname=%s user=%s password=%s sslmode=disable",
			host, port, database, user, password),
	}
}

// MigrateFromFile runs migration from a specific file path
// This is used when migrations are in the project directory
func MigrateFromFile(ctx context.Context, migrationFile, connString string) error {
	content, err := os.ReadFile(migrationFile)
	if err != nil {
		return fmt.Errorf("failed to read migration file: %w", err)
	}

	conn, err := pgx.Connect(ctx, connString)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer func() { _ = conn.Close(ctx) }()

	_, err = conn.Exec(ctx, string(content))
	if err != nil {
		return fmt.Errorf("failed to execute migration: %w", err)
	}

	return nil
}
