package db

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func Init(ctx context.Context) error {
	if Pool != nil {
		return nil
	}

	connStr := "postgres://imart:imart@localhost:5432/gin_db?sslmode=disable"

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var err error
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		fmt.Println("Unable to create DB pool: %w ", err)
	}

	if err = pool.Ping(ctx); err != nil {
		fmt.Println("UnablUnable ping to DB: %w ", err)
	}

	log.Println("Succeed connect to postgres DB using pool ")
	Pool = pool
	return nil
}
