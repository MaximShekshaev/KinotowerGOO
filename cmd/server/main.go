package main

import (
	"fmt"
	"log/slog"
	"os"

	core_server "github.com/MaximShekshaev/kinotowerGOO/internal/core/server"
	"github.com/MaximShekshaev/kinotowerGOO/internal/repository"
)

func main() {
	slog.Info("Starting server...")

	// Get database configuration from environment
	dbUser := getEnv("POSTGRES_USER", "postgres")
	dbPassword := getEnv("POSTGRES_PASSWORD", "123456")
	dbName := getEnv("POSTGRES_DB", "kinotower")
	dbHost := getEnv("POSTGRES_HOST", "localhost")
	dbPort := getEnv("POSTGRES_PORT", "5432")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	// Initialize database
	db, err := repository.NewDB(dsn)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		return
	}
	defer db.Close()

	server := core_server.NewServer(db)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("Server error", "error", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
