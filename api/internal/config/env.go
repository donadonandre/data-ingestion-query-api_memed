package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

type AppConfig struct {
	DBDSN             string
	Port              string
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration
}

func Load() *AppConfig {
	return &AppConfig{
		DBDSN:             getEnvOrFatal("DB_DSN"),
		Port:              getEnvOrDefault("PORT", "8000"),
		DBMaxOpenConns:    getEnvAsIntOrDefault("DB_MAX_OPEN_CONNS", 10),
		DBMaxIdleConns:    getEnvAsIntOrDefault("DB_MAX_IDLE_CONNS", 10),
		DBConnMaxLifetime: time.Duration(getEnvAsIntOrDefault("DB_CONN_MAX_LIFETIME_MINUTES", 5)) * time.Minute,
	}
}

func getEnvOrFatal(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("Erro crítico: variável %s não definida", key)
	}
	return val
}

func getEnvOrDefault(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

func getEnvAsIntOrDefault(key string, fallback int) int {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	intVal, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return intVal
}
