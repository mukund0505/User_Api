package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect opens a PostgreSQL connection pool and verifies it with a ping.
// Every repository receives this *pgxpool.Pool — it handles connection
// multiplexing internally, so you never manage individual connections.
//
// The signature (pool, closeFn, error) is intentionally the same shape as
// the old Mongo version so main.go barely changed.
func Connect(dsn string) (*pgxpool.Pool, func(), error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("pgxpool.New: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("postgres ping: %w", err)
	}

	log.Println("connected to PostgreSQL")

	return pool, pool.Close, nil
}
