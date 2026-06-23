package main

import (
	"context"
	"log"
	"os"
	"tr-api/internal/external/postgres"

	"tr-api/internal/app"
	"tr-api/internal/lib/setup"
)

func main() {
	ctx := context.Background()

	cfg, err := app.GetConfig()
	if err != nil {
		log.Fatalf("failed to get config: %v", err)
	}

	pool, err := postgres.Open(ctx, cfg.Postgres)
	if err != nil {
		log.Fatalf("unable to create connection pool: %v", err)
	}

	err = setup.RecreateSchema(pool)
	if err != nil {
		log.Fatalf("unable to recreate schema: %v", err)
	}

	err = setup.Populate(ctx, pool)
	if err != nil {
		log.Fatalf("unable to populate database: %v", err)
	}

	os.Exit(0)
}
