package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

// InitDatabase initializes the SQLite database and creates tables
func InitDatabase(dbPath string) (*sql.DB, error) {
	// Create database file if it doesn't exist
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
		return nil, err
	}

	// Test the connection
	err = db.Ping()
	if err != nil {
		log.Fatalf("Failed to ping database: %v", err)
		return nil, err
	}

	log.Println("✓ Database connection established")

	// Read schema file
	schemaFile := "migrations/schema.sql"
	schemaContent, err := os.ReadFile(schemaFile)
	if err != nil {
		log.Fatalf("Failed to read schema file: %v", err)
		return nil, err
	}

	// Execute schema
	_, err = db.Exec(string(schemaContent))
	if err != nil {
		log.Fatalf("Failed to execute schema: %v", err)
		return nil, err
	}

	log.Println("✓ Database tables created/verified")

	// Run seeder
	err = SeedDatabase(db)
	if err != nil {
		log.Fatalf("Failed to seed database: %v", err)
		return nil, err
	}

	return db, nil
}

// CloseDatabase closes the database connection
func CloseDatabase(db *sql.DB) error {
	if db != nil {
		return db.Close()
	}
	return nil
}
