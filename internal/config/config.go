package config

import "os"

type Config struct {
	Port     string
	LogLevel string
}

func Load() Config {
	cfg := Config{
		Port:     ":8080",
		LogLevel: "info",
	}

	if port := os.Getenv("PORT"); port != "" {
		cfg.Port = ":" + port
	}

	if level := os.Getenv("LOG_LEVEL"); level != "" {
		cfg.LogLevel = level
	}

	return cfg
}
