package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	if len(os.Args) < 2 {
		log.Fatal("Usage: dbmanager create | drop --force")
	}

	adminURL, databaseName, err := adminDatabaseURL(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("pgx", adminURL)
	if err != nil {
		log.Fatal("failed to open database:", err)
	}
	defer db.Close()

	ctx := context.Background()
	if err := db.PingContext(ctx); err != nil {
		log.Fatal("failed to connect to database:", err)
	}

	name := quoteIdentifier(databaseName)

	switch os.Args[1] {
	case "create":
		if len(os.Args) != 2 {
			log.Fatal("Usage: dbmanager create")
		}

		_, err = db.ExecContext(ctx, fmt.Sprintf("CREATE DATABASE %s", name))
	case "drop":
		if len(os.Args) != 3 || os.Args[2] != "--force" {
			log.Fatal("Usage: dbmanager drop --force")
		}

		_, err = db.ExecContext(ctx, fmt.Sprintf("DROP DATABASE %s WITH (FORCE)", name))
	default:
		log.Fatal("Usage: dbmanager create | drop --force")
	}

	if err != nil {
		log.Fatal("failed to execute command:", err)
	}
}

func adminDatabaseURL(rawURL string) (string, string, error) {
	if rawURL == "" {
		return "", "", fmt.Errorf("DATABASE_URL is required")
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return "", "", fmt.Errorf("parse DATABASE_URL: %w", err)
	}

	databaseName := strings.TrimPrefix(u.Path, "/")
	if databaseName == "" || databaseName == "postgres" {
		return "", "", fmt.Errorf("DATABASE_URL must name a non-postgres database")
	}

	u.Path = "/postgres"
	u.RawPath = ""

	return u.String(), databaseName, nil
}

func quoteIdentifier(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}
