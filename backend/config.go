package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config хранит все основные настройки приложения.
type Config struct {
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string

	ServerPort int

	JWTSecret              string
	AccessTokenTTLMinutes  int
	RefreshTokenTTLMinutes int
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// LoadConfig считывает переменные окружения и парсит их в структуру.
// Значения по умолчанию:
//   - DB_HOST: localhost
//   - DB_PORT: 5433 (порт, который проброшен из docker-compose)
//   - DB_USER: bookstore
//   - DB_PASSWORD: bookstore
//   - DB_NAME: bookstore
//   - SERVER_PORT: 3000
//   - JWT_SECRET: секрет для подписи JWT
//   - ACCESS_TOKEN_TTL_MINUTES: время жизни access-токена в минутах (по умолчанию 15)
//   - REFRESH_TOKEN_TTL_MINUTES: время жизни refresh-токена в минутах (по умолчанию 1440 = 24 часа)
func LoadConfig() (*Config, error) {
	// Пытаемся загрузить переменные окружения из .env файла.
	// Если файла нет – это не ошибка, просто будут использованы значения из окружения/дефолты.
	_ = godotenv.Load()

	dbPortStr := getenv("DB_PORT", "5433")
	dbPort, err := strconv.Atoi(dbPortStr)
	if err != nil {
		return nil, fmt.Errorf("invalid DB_PORT=%q: %w", dbPortStr, err)
	}

	serverPortStr := getenv("SERVER_PORT", "3000")
	serverPort, err := strconv.Atoi(serverPortStr)
	if err != nil {
		return nil, fmt.Errorf("invalid SERVER_PORT=%q: %w", serverPortStr, err)
	}

	accessTTLStr := getenv("ACCESS_TOKEN_TTL_MINUTES", "15")
	accessTTL, err := strconv.Atoi(accessTTLStr)
	if err != nil {
		return nil, fmt.Errorf("invalid ACCESS_TOKEN_TTL_MINUTES=%q: %w", accessTTLStr, err)
	}

	refreshTTLStr := getenv("REFRESH_TOKEN_TTL_MINUTES", "1440")
	refreshTTL, err := strconv.Atoi(refreshTTLStr)
	if err != nil {
		return nil, fmt.Errorf("invalid REFRESH_TOKEN_TTL_MINUTES=%q: %w", refreshTTLStr, err)
	}

	cfg := &Config{
		DBHost:                 getenv("DB_HOST", "localhost"),
		DBPort:                 dbPort,
		DBUser:                 getenv("DB_USER", "bookstore"),
		DBPassword:             getenv("DB_PASSWORD", "bookstore"),
		DBName:                 getenv("DB_NAME", "bookstore"),
		ServerPort:             serverPort,
		JWTSecret:              getenv("JWT_SECRET", "super-secret-for-dev-change-me"),
		AccessTokenTTLMinutes:  accessTTL,
		RefreshTokenTTLMinutes: refreshTTL,
	}

	return cfg, nil
}


