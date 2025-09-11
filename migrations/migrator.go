package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	var migrationsPath, pgConnectionString string

	flag.StringVar(&migrationsPath, "migrations-path", "", "path to migrations")
	flag.StringVar(&pgConnectionString, "pg-conn", "", "PostgreSQL connection string")
	flag.Parse()

	if migrationsPath == "" {
		log.Fatal("migrationsPath is required")
	}
	if pgConnectionString == "" {
		log.Fatal("pgConnectionString is required")
	}

	m, err := migrate.New(
		"file://"+migrationsPath,
		pgConnectionString,
	)

	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}

	if err := m.Up(); err != nil {
		if err == migrate.ErrNoChange {
			fmt.Println("no migrations to apply")
			return
		}
		log.Fatalf("Failed to apply migrations: %v", err)
	}

	fmt.Println("Migrations applied successfully")
}
