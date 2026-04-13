package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// Get database connection details from environment
	dbHost := getEnv("MYSQL_HOST", "localhost")
	dbPort := getEnv("MYSQL_PORT", "3306")
	dbName := getEnv("MYSQL_DATABASE", "pharma_platform")
	dbUser := getEnv("MYSQL_USER", "platform_user")
	dbPassword := getEnv("MYSQL_PASSWORD", "platform_pass")
	
	// Build connection string
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=Local", 
		dbUser, dbPassword, dbHost, dbPort, dbName)
	
	// Connect to database
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	
	// Test connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	
	log.Println("Connected to database successfully")
	
	// Get migrations directory
	migrationsDir := getEnv("MIGRATIONS_DIR", "./migrations")
	
	// Run migrations
	if err := runMigrations(db, migrationsDir); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	
	log.Println("All migrations completed successfully")
}

func runMigrations(db *sql.DB, migrationsDir string) error {
	// Create migrations table if it doesn't exist
	createMigrationsTable := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			id INT AUTO_INCREMENT PRIMARY KEY,
			version VARCHAR(255) NOT NULL UNIQUE,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`
	
	if _, err := db.Exec(createMigrationsTable); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}
	
	// Get migration files
	migrationFiles, err := filepath.Glob(filepath.Join(migrationsDir, "*.sql"))
	if err != nil {
		return fmt.Errorf("failed to read migration files: %w", err)
	}
	
	// Sort migration files
	for i := 0; i < len(migrationFiles); i++ {
		for j := i + 1; j < len(migrationFiles); j++ {
			if migrationFiles[i] > migrationFiles[j] {
				migrationFiles[i], migrationFiles[j] = migrationFiles[j], migrationFiles[i]
			}
		}
	}
	
	// Run each migration
	for _, file := range migrationFiles {
		filename := filepath.Base(file)
		version := strings.TrimSuffix(filename, ".sql")
		
		// Check if migration has already been applied
		var applied bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = ?)", version).Scan(&applied)
		if err != nil {
			return fmt.Errorf("failed to check migration status for %s: %w", version, err)
		}
		
		if applied {
			log.Printf("Migration %s already applied, skipping", version)
			continue
		}
		
		// Read migration file
		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", file, err)
		}
		
		// Execute migration
		log.Printf("Applying migration: %s", version)
		
		// Split content by semicolons and execute each statement
		statements := strings.Split(string(content), ";")
		
		// Begin transaction
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction for migration %s: %w", version, err)
		}
		
		for _, stmt := range statements {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" {
				continue
			}
			
			if _, err := tx.Exec(stmt); err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to execute migration statement in %s: %w\nStatement: %s", version, err, stmt)
			}
		}
		
		// Record migration
		if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES (?)", version); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to record migration %s: %w", version, err)
		}
		
		// Commit transaction
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit migration %s: %w", version, err)
		}
		
		log.Printf("Successfully applied migration: %s", version)
	}
	
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
