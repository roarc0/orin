//go:build ignore

package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/roarc/orin/backend/internal/config"
	"github.com/roarc/orin/backend/internal/db"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	pool, err := db.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	sqlDB := stdlib.OpenDBFromPool(pool)

	rows, err := sqlDB.QueryContext(context.Background(), "SELECT id, public_id, fields FROM notes LIMIT 10")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var pid string
		var fields []byte
		if err := rows.Scan(&id, &pid, &fields); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Note ID: %d, Public ID: %s, Fields: %s\n", id, pid, string(fields))
	}
}
