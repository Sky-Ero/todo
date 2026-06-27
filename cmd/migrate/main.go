package main

import (
	"database/sql"
	"flag"
	"io/fs"
	"log"
	"os"
	"todo-service/internal/platform/config"
	"todo-service/migrations"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {

	var serviceName = flag.String("service", "", "Service name")
	flag.Parse()

	var fs fs.FS
	switch *serviceName {
	case "auth":
		fs = migrations.AuthFS
	case "tasks":
		fs = migrations.TasksFS
	case "telegram":
		fs = migrations.TelegramFS
	default:
		log.Fatalf("Unknown service name: %s", *serviceName)
	}

	cfg, err := config.Load[config.Postgres]("POSTGRES_")
	if err != nil {
		log.Fatalf("Could not load config: %v", err)
	}

	dsn := cfg.DSN

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Could not connect to the database: %v", err)
	}
	defer db.Close()

	goose.SetBaseFS(fs)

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
