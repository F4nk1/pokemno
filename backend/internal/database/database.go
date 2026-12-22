package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/tracer"
)

type Database struct {
	Db *sql.DB
}

func NewDataBase(ctx context.Context, cfg *config.Config) (*Database, error) {
	tracer.Debug(ctx, "Initializing database connection")

	db, err := sql.Open(cfg.Database.Driver, cfg.GetStringDBConnection())
	if err != nil {
		tracer.Errorf(ctx, "Failed to open database connection: %s", err)
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		tracer.Errorf(ctx, "Failed to ping database: %s", err)
		return nil, fmt.Errorf("cannot connect to database: %w", err)
	}

	tracer.Debug(ctx, "Connected to database successfully")
	return &Database{Db: db}, nil
}

func (c *Database) Ping(ctx context.Context) error {
	if c == nil || c.Db == nil {
		return fmt.Errorf("database connection is not initialized")
	}
	return c.Db.PingContext(ctx)
}

func (c *Database) Close() error {
	if c == nil || c.Db == nil {
		return nil
	}
	return c.Db.Close()
}
