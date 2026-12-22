package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/database"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/realtime"
	"github.com/F4nk1/pokemno/backend/internal/server"
	"github.com/F4nk1/pokemno/backend/internal/service"
	"github.com/F4nk1/pokemno/backend/internal/tracer"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.NewConfiguration()
	if err := cfg.Validate(); err != nil {
		tracer.Fatal(ctx, err)
	}

	dataDir := os.Getenv("GAME_DATA_DIR")
	if dataDir == "" {
		dataDir = "data"
	}
	catalog, err := gamedata.Load(dataDir)
	if err != nil {
		tracer.Fatal(ctx, err)
	}
	tracer.Infof(ctx, "Loaded Spanish catalog from Pokeemerald-Base-Hispana: %d species, %d moves, %d items, %d maps",
		len(catalog.SpeciesList), len(catalog.Moves), len(catalog.Items), len(catalog.World.Maps))

	tracer.Infof(ctx, "Starting database host '%s:%s'", cfg.Database.Host, cfg.Database.Port)

	conn, err := database.NewDataBase(ctx, cfg)
	if err != nil {
		tracer.Fatal(ctx, err)
	}
	defer conn.Close()

	svc := service.NewService(conn, catalog)
	hub := realtime.NewHub()
	srv := server.NewServer(svc, catalog, hub, cfg)

	serverHost := fmt.Sprintf(":%s", cfg.Server.Port)
	// ReadTimeout/WriteTimeout are intentionally omitted because global HTTP timeouts kill live
	// WebSocket connections on /ws; deadlines are enforced per-frame inside internal/server/ws_conn.go.
	httpServer := &http.Server{
		Addr:              serverHost,
		Handler:           srv.Handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		tracer.Infof(ctx, "Starting server on %s (env=%s)", serverHost, cfg.Server.Env)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			tracer.Fatal(ctx, err)
		}
	}()

	<-ctx.Done()
	tracer.Infof(context.Background(), "Shutting down gracefully...")
	hub.CloseAll()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		tracer.Errorf(shutdownCtx, "Graceful shutdown error: %v", err)
	}
}
