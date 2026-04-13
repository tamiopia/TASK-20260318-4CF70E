package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/yoni/pharma-compliance-platform/internal/config"
)

type DB struct {
	SQL *sql.DB
}

func Open(cfg config.Config) (*DB, error) {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true&multiStatements=true",
		cfg.MySQLUser,
		cfg.MySQLPassword,
		cfg.MySQLHost,
		cfg.MySQLPort,
		cfg.MySQLDatabase,
	)

	sqlDB, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	sqlDB.SetConnMaxLifetime(10 * time.Minute)
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)

	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}

	return &DB{SQL: sqlDB}, nil
}

func (db *DB) Close() error {
	return db.SQL.Close()
}

func (db *DB) Ping() error {
	return db.SQL.Ping()
}

func (db *DB) Migrate(dir string) error {
	if _, err := db.SQL.Exec(`
CREATE TABLE IF NOT EXISTS schema_migrations (
  name VARCHAR(255) PRIMARY KEY,
  applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
)`); err != nil {
		return fmt.Errorf("ensure schema_migrations: %w", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		files = append(files, filepath.Join(dir, entry.Name()))
	}

	sort.Strings(files)

	for _, file := range files {
		var alreadyApplied bool
		if err := db.SQL.QueryRow(
			"SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE name = ?)",
			filepath.Base(file),
		).Scan(&alreadyApplied); err != nil {
			return fmt.Errorf("check migration %s: %w", filepath.Base(file), err)
		}
		if alreadyApplied {
			continue
		}

		content, err := os.ReadFile(file)
		if err != nil {
			return err
		}

		if strings.TrimSpace(string(content)) == "" {
			continue
		}

		if _, err := db.SQL.Exec(string(content)); err != nil {
			return fmt.Errorf("apply migration %s: %w", filepath.Base(file), err)
		}

		if _, err := db.SQL.Exec(
			"INSERT INTO schema_migrations (name) VALUES (?)",
			filepath.Base(file),
		); err != nil {
			return fmt.Errorf("record migration %s: %w", filepath.Base(file), err)
		}
	}

	return nil
}
