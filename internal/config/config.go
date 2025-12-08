package config

import (
	"log/slog"
	"os"
	"w3b-demo/internal/infrastructure/logger"

	"github.com/joho/godotenv"
)

type Config struct {
	Ip           string `json:"ip"`
	Port         string `json:"port"`
	LogLevel     string `json:"log_level"`
	PrivateKey   string
	ChainConfigs map[string]ChainConfig
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	slog.Info("Configuration loaded")
	return fallback
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		slog.Info("No .env file found, using environment variables")
	}

	return &Config{
		Ip:           getEnv("SERVICE_IP", "127.0.0.1"),
		Port:         getEnv("SERVICE_PORT", "8080"),
		LogLevel:     getEnv("LOG_LEVEL", logger.INFO),
		PrivateKey:   getEnv("PRIVATE_KEY", ""),
		ChainConfigs: GetSupportedChains(),
	}
}
