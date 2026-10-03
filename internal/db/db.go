package db 

import (
	"context"
	"os"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool(ctx context.Context, databaseUrl string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseUrl)
	if err != nil {
		os.Stderr.WriteString("Failed to create Postgres connection pool: " + err.Error() + "\n")
		return nil, err
	}

	err = pool.Ping(ctx)
	if err != nil {
		os.Stderr.WriteString("Failed to ping Postgres database: " + err.Error() + "\n")
		return nil, err
	}


	return pool, nil
}