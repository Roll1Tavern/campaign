package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/Roll1Tavern/campaign/internal/config"
	"github.com/Roll1Tavern/campaign/internal/router"
)

func main() {
	level := parseLogLevel(os.Getenv("LOG_LEVEL"))
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	}))
	slog.SetDefault(logger)

	cfg, err := config.LoadFromEnv()
	if err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	slog.Info("campaign listening", "address", cfg.Address())

	if err := http.ListenAndServe(cfg.Address(), router.New()); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}

func parseLogLevel(raw string) slog.Level {
	if raw == "" {
		return slog.LevelInfo
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(raw)); err != nil {
		return slog.LevelInfo
	}
	return level
}
