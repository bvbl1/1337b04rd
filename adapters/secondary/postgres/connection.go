package postgres

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"

	"log/slog"
)

func ConnectToDb() (*sql.DB, error) {
	dbHost := os.Getenv("DB_HOST")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	postgresConnStr := "host=" + dbHost + " user=" + dbUser + " password=" + dbPassword + " dbname=" + dbName + " sslmode=disable"

	db, err := sql.Open("postgres", postgresConnStr)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		return nil, fmt.Errorf("connection error: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		slog.Error("Failed to connect to database", "error", err)
		return nil, fmt.Errorf("connection error: %w", err)
	}

	slog.Info("PostgreSQL succesfully connected!")
	return db, nil
}
