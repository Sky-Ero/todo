package main

import (
	"database/sql"
	"log"
	"os"
	"todo-service/internal/platform/config"
	"todo-service/migrations"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	config := config.Load()

	dsn := config.Postgres.DSN

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Could not connect to the database: %v", err)
	}
	defer db.Close()

	goose.SetBaseFS(migrations.FS)

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("Could not set goose dialect: %v", err)
	}

	migrationDirection := os.Getenv("MIGRATE_DIRECTION")
	if migrationDirection == "down" {
		log.Println("Rolling back database migrations...")
		if err := goose.Down(db, "."); err != nil {
			log.Fatalf("Error rolling back migrations: %v", err)
		}
		log.Println("Migrations rolled back successfully!")
		return
	}

	log.Println("Running database migrations...")

	if err := goose.Up(db, "."); err != nil {
		log.Fatalf("Error running migrations: %v", err)
	}

	log.Println("Migrations applied successfully!")
}
