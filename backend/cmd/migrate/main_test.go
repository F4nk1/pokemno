package main

import (
	"os"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"
)

func TestGooseMigrationsParseAndSequence(t *testing.T) {
	migrations, err := goose.CollectMigrations("../../../database/migrations", 0, goose.MaxVersion)
	if err != nil {
		t.Fatalf("collect migrations: %v", err)
	}
	if len(migrations) < 2 {
		t.Fatalf("expected at least 2 migrations, got %d", len(migrations))
	}
	if migrations[0].Version != 1 || migrations[1].Version != 2 {
		t.Fatalf("unexpected migration versions: %d, %d", migrations[0].Version, migrations[1].Version)
	}
	for _, m := range migrations {
		if !strings.HasSuffix(m.Source, ".sql") {
			t.Fatalf("migration %d: expected .sql source, got %q", m.Version, m.Source)
		}
		raw, err := os.ReadFile(m.Source)
		if err != nil {
			t.Fatalf("read migration %s: %v", m.Source, err)
		}
		txt := string(raw)
		if !strings.Contains(txt, "-- +goose Up") || !strings.Contains(txt, "-- +goose Down") {
			t.Fatalf("migration %s must contain both -- +goose Up and -- +goose Down directives", m.Source)
		}
	}
}
