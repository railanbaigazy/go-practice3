package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

const dbURL = "postgres://postgres:postgres@localhost:5432/expense_tracker?sslmode=disable"

func main() {
	db, err := sql.Open("postgres", dbURL)

	if err != nil {
		log.Fatal("Failed to connect to DB:", err)
	}

	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("DB not reachable:", err)
	}

	fmt.Println("Connected to DB...")

	verifyTables(db)
}

func verifyTables(db *sql.DB) {
	tables := []string{"users", "categories", "expenses"}

	for _, table := range tables {
		var exists bool
		query := `SELECT EXISTS (
			SELECT 1 
			FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name = $1
		)`

		if err := db.QueryRow(query, table).Scan(&exists); err != nil {
			log.Fatalf("Error checking table '%s': %v", table, err)
		}

		if exists {
			fmt.Printf("Table '%s' exists!\n", table)
		} else {
			fmt.Printf("Table '%s' does not exist(.\n", table)
		}
	}
}
