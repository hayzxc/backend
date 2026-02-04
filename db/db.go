package db

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func Connect() error {
	databaseUrl := os.Getenv("DATABASE_URL")
	if databaseUrl == "" {
		return fmt.Errorf("DATABASE_URL is not set")
	}

	// Handle Prisma Accelerate URL scheme
	if len(databaseUrl) > 15 && databaseUrl[:15] == "prisma+postgres" {
		databaseUrl = "postgres" + databaseUrl[15:]
	}

	var err error
	Pool, err = pgxpool.New(context.Background(), databaseUrl)
	if err != nil {
		return fmt.Errorf("unable to create connection pool: %v", err)
	}

	if err := Pool.Ping(context.Background()); err != nil {
		return fmt.Errorf("unable to ping database: %v", err)
	}

	return nil
}

func Close() {
	if Pool != nil {
		Pool.Close()
	}
}
