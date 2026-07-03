package config

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Migration struct {
	Version string
	Up      string
	Down    string
}

func RunMigrations(db *sql.DB, migrationsDir string) error {
	// Create schema_migrations table
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("create schema_migrations table: %w", err)
	}

	// Read migration files
	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	migrations := make(map[string]*Migration)
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		name := file.Name()
		if !strings.HasSuffix(name, ".sql") {
			continue
		}

		parts := strings.Split(name, "_")
		if len(parts) < 2 {
			continue
		}

		version := parts[0]
		if migrations[version] == nil {
			migrations[version] = &Migration{Version: version}
		}

		content, err := os.ReadFile(filepath.Join(migrationsDir, name))
		if err != nil {
			return fmt.Errorf("read migration file %s: %w", name, err)
		}

		if strings.HasSuffix(name, ".up.sql") {
			migrations[version].Up = string(content)
		} else if strings.HasSuffix(name, ".down.sql") {
			migrations[version].Down = string(content)
		}
	}

	// Sort by version
	var versions []string
	for v := range migrations {
		versions = append(versions, v)
	}
	sort.Strings(versions)

	// Apply migrations
	for _, version := range versions {
		var exists bool
		err := db.QueryRow("SELECT 1 FROM schema_migrations WHERE version = ?", version).Scan(&exists)
		if err == nil {
			// Already applied
			continue
		}

		m := migrations[version]
		if m.Up == "" {
			continue
		}

		_, err = db.Exec(m.Up)
		if err != nil {
			return fmt.Errorf("apply migration %s: %w", version, err)
		}

		_, err = db.Exec("INSERT INTO schema_migrations (version) VALUES (?)", version)
		if err != nil {
			return fmt.Errorf("record migration %s: %w", version, err)
		}

		fmt.Printf("Applied migration: %s\n", version)
	}

	return nil
}
