package config

import "w3b-demo/internal/infrastructure/logger"

type Config struct {
	Ip       string `json:"ip"`
	Port     string `json:"port"`
	LogLevel string `json:"log_level"`
}

func LoadConfig() *Config {
	return &Config{
		Ip:       "0.0.0.0",
		Port:     "8080",
		LogLevel: logger.DEBUG,
	}
}
