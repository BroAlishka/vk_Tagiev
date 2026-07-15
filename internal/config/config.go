package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort       string
	DatabaseURL    string
	JWTSecret      string
	JWTTTL         time.Duration
	FrontendOrigin string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	ttlHoursRaw := getEnv("JWT_TTL_HOURS", "24")
	ttlHours, err := strconv.Atoi(ttlHoursRaw)
	if err != nil || ttlHours <= 0 {
		return nil, fmt.Errorf("JWT_TTL_HOURS must be a positive integer")
	}

	return &Config{
		HTTPPort:       getEnv("HTTP_PORT", "8080"),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://quiz:quiz@localhost:5432/quiz?sslmode=disable"),
		JWTSecret:      jwtSecret,
		JWTTTL:         time.Duration(ttlHours) * time.Hour,
		FrontendOrigin: getEnv("FRONTEND_ORIGIN", "http://localhost:5173"),
	}, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
