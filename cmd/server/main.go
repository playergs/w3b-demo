package main

import (
	"log/slog"
	"os"
	"w3b-demo/internal/app"
	"w3b-demo/internal/config"
	"w3b-demo/internal/infrastructure/logger"
)

func main() {
	cfg := config.LoadConfig()

	logger.New(cfg.LogLevel, os.Stdout)

	slog.Info("Configuration loaded")

	application := app.NewApp(cfg)

	slog.Info("Application initialized")

	application.Start()
}
