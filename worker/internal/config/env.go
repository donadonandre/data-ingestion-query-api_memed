package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

type AppConfig struct {
	DBDSN             string
	CSVFilePath       string
	WorkerPoolSize    int
	BatchSize         int
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration
}

func Load() *AppConfig {
	return &AppConfig{
		DBDSN:             getEnvOrFatal("DB_DSN"),
		CSVFilePath:       getEnvOrDefault("CSV_FILE_PATH", "/app/segmentations.csv"),
		WorkerPoolSize:    getEnvAsIntOrDefault("WORKER_POOL_SIZE", 5),
		BatchSize:         getEnvAsIntOrDefault("BATCH_SIZE", 1000),
		DBMaxOpenConns:    getEnvAsIntOrDefault("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns:    getEnvAsIntOrDefault("DB_MAX_IDLE_CONNS", 25),
		DBConnMaxLifetime: time.Duration(getEnvAsIntOrDefault("DB_CONN_MAX_LIFETIME_MINUTES", 0)) * time.Minute,
	}
}

func getEnvOrFatal(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("ERRO CRÍTICO: Variável de ambiente obrigatória não definida: %s", key)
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
		log.Printf("AVISO: Variável %s inválida ('%s'). Usando padrão: %d", key, val, fallback)
		return fallback
	}
	return intVal
}
