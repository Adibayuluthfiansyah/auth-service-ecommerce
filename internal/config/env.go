package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

func getEnv(key string) string {
	value, exist := os.LookupEnv(key)
	if !exist {
		return ""
	}
	return value
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	accessDuration, err := time.ParseDuration(getEnv("JWT_ACCESS_TOKEN_DURATION"))
	if err != nil {
		return nil, err
	}

	refreshDuration, err := time.ParseDuration(getEnv("JWT_REFRESH_TOKEN_DURATION"))
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		App: AppConfig{
			Name: getEnv("APP_NAME"),
			Env:  getEnv("APP_ENV"),
			Port: getEnv("APP_PORT"),
		},

		DB: DatabaseConfig{
			Host:     getEnv("DB_HOST"),
			Port:     getEnv("DB_PORT"),
			User:     getEnv("DB_USER"),
			Password: getEnv("DB_PASSWORD"),
			Name:     getEnv("DB_NAME"),
			SSLMode:  getEnv("DB_SSLMODE"),
		},

		JWT: JwtConfig{
			Secret:               getEnv("JWT_SECRET"),
			AccessTokenDuration:  accessDuration,
			RefreshTokenDuration: refreshDuration,
		},
	}

	return cfg, nil
}
