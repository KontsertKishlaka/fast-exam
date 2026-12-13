package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config хранит параметры подключения к БД и порт HTTP-сервера.
type Config struct {
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	AppPort    string
}

// Load загружает параметры из .env (если файл есть) и переменных окружения.
func Load() (Config, error) {
	// Игнорируем отсутствие .env, чтобы приложение работало и при экспорте переменных в ОС.
	_ = godotenv.Load()

	cfg := Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5433"),
		DBName:     getEnv("DB_NAME", "chudo_obuv"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		AppPort:    getEnv("APP_PORT", "8080"),
	}

	if cfg.DBName == "" || cfg.DBUser == "" {
		return cfg, fmt.Errorf("не заданы обязательные параметры DB_NAME или DB_USER")
	}

	return cfg, nil
}

// DSN формирует строку подключения к PostgreSQL для драйвера pgx/stdlib.
func (c Config) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
}

func getEnv(key string, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}
