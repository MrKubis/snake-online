package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	gameservice "github.com/MrKubis/snake-online/internal/game-service"
	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		slog.Error("env loading failed")
		os.Exit(1)
	}

	cfg := gameservice.ConfigFromEnv()
	gs, err := gameservice.NewGameService(cfg)
	if err != nil {
		slog.Error("startup failed", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	listen, err := net.Listen("tcp", cfg.ServerAddr)
	if err != nil {
		slog.Error("Server listen failed", "addr", cfg.ServerAddr)
		os.Exit(1)
	}

	srv := &http.Server{Handler: gs.Routes()}
	go func() {
		slog.Info("HTTP server listening", "addr", cfg.PodAddr)
		if err := srv.Serve(listen); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("HTTP server failed", "error", err)
			stop()
		}
	}()

	gs.Start(ctx)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("http shutdown failed", "error", err)
	}
}
