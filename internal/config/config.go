package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
}

type ServerConfig struct {
	Host string
	Port int
}

type DatabaseConfig struct {
	URL string
}

type RedisConfig struct {
	URL string
}

func Load() (Config, error) {
	port, err := strconv.Atoi(getenv("SERVER_PORT", "8080"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid SERVER_PORT: %w", err)
	}

	return Config{
		Server:   ServerConfig{Host: getenv("SERVER_HOST", "0.0.0.0"), Port: port},
		Database: DatabaseConfig{URL: getenv("DATABASE_URL", "postgres://soul:soul@localhost:5432/soul?sslmode=disable")},
		Redis:    RedisConfig{URL: getenv("REDIS_URL", "redis://localhost:6379/0")},
	}, nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
