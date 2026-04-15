package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool initializes a connection pool to the database
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	//Parse the connection string into a configuration object
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("error parsing db url: %w", err)
	}

	// Pool settings 
	config.MaxConns = 10                      
	config.MaxConnIdleTime = time.Minute * 5  // Close idle connections after 5 mins

	// Create the pool using config
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("error creating pool: %w", err)
	}
	
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	return pool, nil
}