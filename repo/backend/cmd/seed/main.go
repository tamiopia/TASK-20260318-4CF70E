package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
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
	
	// Seed initial data
	if err := seedInitialData(db); err != nil {
		log.Fatalf("Failed to seed initial data: %v", err)
	}
	
	log.Println("Initial data seeded successfully")
}

func seedInitialData(db *sql.DB) error {
	// Seed institutions
	if err := seedInstitutions(db); err != nil {
		return fmt.Errorf("failed to seed institutions: %w", err)
	}
	
	// Seed departments
	if err := seedDepartments(db); err != nil {
		return fmt.Errorf("failed to seed departments: %w", err)
	}
	
	// Seed teams
	if err := seedTeams(db); err != nil {
		return fmt.Errorf("failed to seed teams: %w", err)
	}
	
	// Seed users
	if err := seedUsers(db); err != nil {
		return fmt.Errorf("failed to seed users: %w", err)
	}
	
	// Seed file whitelist
	if err := seedFileWhitelist(db); err != nil {
		return fmt.Errorf("failed to seed file whitelist: %w", err)
	}
	
	return nil
}

func seedInstitutions(db *sql.DB) error {
	log.Println("Seeding institutions...")
	
	institutions := []struct {
		name string
		code string
		status string
	}{
		{"PharmaCorp International", "PH001", "active"},
		{"MediCare Solutions", "MC002", "active"},
		{"HealthTech Systems", "HT003", "active"},
	}
	
	for _, inst := range institutions {
		// Check if institution already exists
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM institutions WHERE code = ?", inst.code).Scan(&count)
		if err != nil {
			return err
		}
		
		if count == 0 {
			_, err := db.Exec(`
				INSERT INTO institutions (name, code, status, created_at, created_by) 
				VALUES (?, ?, ?, NOW(), 1)
			`, inst.name, inst.code, inst.status)
			
			if err != nil {
				return err
			}
			
			log.Printf("Created institution: %s", inst.name)
		}
	}
	
	return nil
}

func seedDepartments(db *sql.DB) error {
	log.Println("Seeding departments...")
	
	departments := []struct {
		institutionID uint64
		name         string
		code         string
		status       string
	}{
		{1, "Compliance Department", "COMP", "active"},
		{1, "Recruitment Department", "REC", "active"},
		{1, "IT Department", "IT", "active"},
		{2, "Quality Assurance", "QA", "active"},
		{2, "Regulatory Affairs", "RA", "active"},
	}
	
	for _, dept := range departments {
		// Check if department already exists
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM departments WHERE code = ? AND institution_id = ?", 
			dept.code, dept.institutionID).Scan(&count)
		if err != nil {
			return err
		}
		
		if count == 0 {
			_, err := db.Exec(`
				INSERT INTO departments (institution_id, name, code, status, created_at, created_by) 
				VALUES (?, ?, ?, ?, NOW(), 1)
			`, dept.institutionID, dept.name, dept.code, dept.status)
			
			if err != nil {
				return err
			}
			
			log.Printf("Created department: %s", dept.name)
		}
	}
	
	return nil
}

func seedTeams(db *sql.DB) error {
	log.Println("Seeding teams...")
	
	teams := []struct {
		institutionID uint64
		departmentID  uint64
		name          string
		code          string
		status        string
	}{
		{1, 1, "Compliance Team Alpha", "CTA", "active"},
		{1, 2, "Recruitment Team Beta", "RTB", "active"},
		{1, 3, "IT Support Team", "ITS", "active"},
		{2, 4, "QA Team Gamma", "QTG", "active"},
		{2, 5, "Regulatory Team Delta", "RTD", "active"},
	}
	
	for _, team := range teams {
		// Check if team already exists
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM teams WHERE code = ? AND institution_id = ?", 
			team.code, team.institutionID).Scan(&count)
		if err != nil {
			return err
		}
		
		if count == 0 {
			_, err := db.Exec(`
				INSERT INTO teams (institution_id, department_id, name, code, status, created_at, created_by) 
				VALUES (?, ?, ?, ?, ?, NOW(), 1)
			`, team.institutionID, team.departmentID, team.name, team.code, team.status)
			
			if err != nil {
				return err
			}
			
			log.Printf("Created team: %s", team.name)
		}
	}
	
	return nil
}

func seedUsers(db *sql.DB) error {
	log.Println("Seeding users...")
	
	adminUsername := getEnv("SEED_ADMIN_USERNAME", "admin")
	adminPassword := getEnv("SEED_ADMIN_PASSWORD", "admin1234")
	adminName := getEnv("SEED_ADMIN_NAME", "System Administrator")
	
	// Hash admin password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash admin password: %w", err)
	}
	
	// Check if admin user already exists
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", adminUsername).Scan(&count)
	if err != nil {
		return err
	}
	
	if count == 0 {
		_, err = db.Exec(`
			INSERT INTO users (
				institution_id, department_id, team_id, 
				username, password_hash, first_name, last_name, 
				email, status, role, created_at, created_by
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'active', 'admin', NOW(), 1)
		`, 1, 1, 1, adminUsername, string(hashedPassword), 
			"System", adminName, adminUsername+"@pharma-platform.com")
		
		if err != nil {
			return err
		}
		
		log.Printf("Created admin user: %s", adminUsername)
	}
	
	// Create additional test users
	testUsers := []struct {
		institutionID uint64
		departmentID  uint64
		teamID        uint64
		username      string
		firstName     string
		lastName      string
		email         string
		password      string
		role          string
	}{
		{1, 1, 1, "compliance_manager", "John", "Manager", "john.manager@pharma-platform.com", "manager123", "manager"},
		{1, 2, 2, "recruiter", "Jane", "Smith", "jane.smith@pharma-platform.com", "recruiter123", "recruiter"},
		{1, 3, 3, "it_admin", "Mike", "Johnson", "mike.johnson@pharma-platform.com", "admin123", "admin"},
	}
	
	for _, user := range testUsers {
		// Check if user already exists
		err := db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", user.username).Scan(&count)
		if err != nil {
			return err
		}
		
		if count == 0 {
			// Hash password
			hashedPwd, err := bcrypt.GenerateFromPassword([]byte(user.password), bcrypt.DefaultCost)
			if err != nil {
				return fmt.Errorf("failed to hash password for %s: %w", user.username, err)
			}
			
			_, err = db.Exec(`
				INSERT INTO users (
					institution_id, department_id, team_id,
					username, password_hash, first_name, last_name,
					email, status, role, created_at, created_by
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'active', ?, NOW(), 1)
			`, user.institutionID, user.departmentID, user.teamID,
				user.username, string(hashedPwd), user.firstName, user.lastName,
				user.email, user.role)
			
			if err != nil {
				return err
			}
			
			log.Printf("Created user: %s", user.username)
		}
	}
	
	return nil
}

func seedFileWhitelist(db *sql.DB) error {
	log.Println("Seeding file whitelist...")
	
	whitelist := []struct {
		extension   string
		mimeType    string
		category    string
		maxSize     uint64
		description string
	}{
		{"pdf", "application/pdf", "document", 10485760, "PDF documents"},
		{"doc", "application/msword", "document", 5242880, "Word documents"},
		{"docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", "document", 5242880, "Word 2007+ documents"},
		{"jpg", "image/jpeg", "image", 5242880, "JPEG images"},
		{"jpeg", "image/jpeg", "image", 5242880, "JPEG images"},
		{"png", "image/png", "image", 5242880, "PNG images"},
		{"txt", "text/plain", "document", 1048576, "Plain text files"},
		{"xls", "application/vnd.ms-excel", "document", 5242880, "Excel spreadsheets"},
		{"xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "document", 5242880, "Excel 2007+ spreadsheets"},
	}
	
	for _, entry := range whitelist {
		// Check if entry already exists
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM file_whitelist WHERE extension = ?", entry.extension).Scan(&count)
		if err != nil {
			return err
		}
		
		if count == 0 {
			_, err := db.Exec(`
				INSERT INTO file_whitelist (extension, mime_type, category, max_size, description, is_active, created_at, updated_at) 
				VALUES (?, ?, ?, ?, ?, true, NOW(), NOW())
			`, entry.extension, entry.mimeType, entry.category, entry.maxSize, entry.description)
			
			if err != nil {
				return err
			}
			
			log.Printf("Created whitelist entry: %s", entry.extension)
		}
	}
	
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
