package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/F4nk1/pokemno/backend/internal/config"
)

func main() {
	dir := flag.String("dir", "../database/migrations", "directory containing goose SQL migrations")
	flag.Parse()

	cmd := "up"
	if flag.NArg() > 0 {
		cmd = flag.Arg(0)
	}

	cfg := config.NewConfiguration()
	dsn := buildPostgresDSN(cfg.Database)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("set goose dialect: %v", err)
	}

	if err := runCommand(ctx, db, *dir, cmd); err != nil {
		log.Fatalf("goose %s failed: %v", cmd, err)
	}
}

func runCommand(ctx context.Context, db *sql.DB, dir, cmd string) error {
	switch cmd {
	case "up":
		return goose.UpContext(ctx, db, dir)
	case "up-one":
		return goose.UpByOneContext(ctx, db, dir)
	case "down":
		return goose.DownContext(ctx, db, dir)
	case "redo":
		return goose.RedoContext(ctx, db, dir)
	case "reset":
		return goose.ResetContext(ctx, db, dir)
	case "status":
		return goose.StatusContext(ctx, db, dir)
	case "version":
		return goose.VersionContext(ctx, db, dir)
	default:
		return fmt.Errorf("unsupported command %q (use: up, up-one, down, redo, reset, status, version)", cmd)
	}
}

func buildPostgresDSN(db config.Database) string {
	if raw := os.Getenv("DATABASE_URL"); raw != "" {
		return raw
	}
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(db.UserName, db.Password),
		Host:   fmt.Sprintf("%s:%s", db.Host, db.Port),
		Path:   db.Name,
	}
	q := u.Query()
	sslMode := db.SSLMode
	if sslMode == "" {
		sslMode = "disable"
	}
	q.Set("sslmode", sslMode)
	u.RawQuery = q.Encode()
	return u.String()
}
