package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
)

func main() {
	_ = godotenv.Load()

	if len(os.Args) < 2 {
		log.Fatal("usage: migrate <up|down|reset --force>")
	}

	reset := len(os.Args) == 3 && os.Args[1] == "reset" && os.Args[2] == "--force"
	up := len(os.Args) == 2 && os.Args[1] == "up"
	down := len(os.Args) == 2 && os.Args[1] == "down"
	if !reset && !up && !down {
		log.Fatal("usage: migrate <up|down|reset --force>")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatal("failed to open database:", err)
	}
	defer db.Close()

	ctx := context.Background()
	if err := db.PingContext(ctx); err != nil {
		log.Fatal("failed to connect to database:", err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatal("failed to set migration dialect:", err)
	}

	if reset {
		if err := resetSchema(ctx, db); err != nil {
			log.Fatal("failed to reset database schema:", err)
		}
	}

	if down {
		if err := goose.DownContext(ctx, db, "db/migrations"); err != nil {
			log.Fatal("failed to roll back migration:", err)
		}
		return
	}

	if err := goose.UpContext(ctx, db, "db/migrations"); err != nil {
		log.Fatal("failed to apply migrations:", err)
	}
}

func resetSchema(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "DROP SCHEMA IF EXISTS public CASCADE"); err != nil {
		return fmt.Errorf("drop public schema: %w", err)
	}

	if _, err := tx.ExecContext(ctx, "CREATE SCHEMA public"); err != nil {
		return fmt.Errorf("create public schema: %w", err)
	}

	if _, err := tx.ExecContext(ctx, "GRANT USAGE ON SCHEMA public TO PUBLIC"); err != nil {
		return fmt.Errorf("grant public schema usage: %w", err)
	}

	return tx.Commit()
}
