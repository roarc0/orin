package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/roarc/orin/backend/internal/db"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL not set")
	}

	// Resolve migrations dir relative to this binary's source location.
	// In production, pass MIGRATIONS_DIR env var.
	migrationsDir := os.Getenv("MIGRATIONS_DIR")
	if migrationsDir == "" {
		_, filename, _, _ := runtime.Caller(0)
		migrationsDir = filepath.Join(filepath.Dir(filename), "../../migrations")
	}

	if err := db.Migrate(url, migrationsDir); err != nil {
		fmt.Fprintf(os.Stderr, "migration failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("migrations applied")
}
