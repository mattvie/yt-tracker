package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect creates a connection pool to the PostgreSQL database.
func Connect(databaseURL string) (*pgxpool.Pool, error) {
	// Retry logic for database connection, as the backend might start
	// before the database is fully ready (despite 'depends_on').
	var pool *pgxpool.Pool
	var err error

	for i := 0; i < 5; i++ {
		pool, err = pgxpool.New(context.Background(), databaseURL)
		if err == nil {
			// Ping the database to ensure connection is valid
			if err = pool.Ping(context.Background()); err == nil {
				return pool, nil
			}
		}
		log.Printf("Failed to connect to database (attempt %d/5): %v. Retrying in 5 seconds...", i+1, err)
		time.Sleep(5 * time.Second)
	}

	return nil, err
}

// RunMigrations executes all .sql files found in the migrations directory.
func RunMigrations(pool *pgxpool.Pool) error {
	migrationsDir := "./database/migrations"
	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	// Sort files to ensure they run in order (e.g., 001, 002)
	// (Not strictly necessary for one file, but good practice)
	// ... logic to sort files by name ...

	for _, file := range files {
		if filepath.Ext(file.Name()) == ".sql" {
			log.Printf("Running migration: %s", file.Name())
			sqlBytes, err := os.ReadFile(filepath.Join(migrationsDir, file.Name()))
			if err != nil {
				return fmt.Errorf("failed to read migration file %s: %w", file.Name(), err)
			}

			_, err = pool.Exec(context.Background(), string(sqlBytes))
			if err != nil {
				return fmt.Errorf("failed to execute migration %s: %w", file.Name(), err)
			}
		}
	}
	return nil
}
