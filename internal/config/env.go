package config

import (
	"fmt"
	"os"
	"strconv"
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

func getEnvAsInt(key string, fallback int) int {
	value := getEnv(key)
	if value == "" {
		return fallback
	}
	i, err := strconv.Atoi(value)
	if err != nil {
		panic(fmt.Sprintf("%s must be integer %v", key, err))
	}
	return i
}

func getEnvAsDuration(key string, fallback time.Duration) time.Duration {
	value := getEnv(key)
	if value == "" {
		return fallback
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		panic(fmt.Sprintf("%s invalid duration: %v", key, err))
	}
	return d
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
			Host:            getEnv("DB_HOST"),
			Port:            getEnv("DB_PORT"),
			User:            getEnv("DB_USER"),
			Password:        getEnv("DB_PASSWORD"),
			Name:            getEnv("DB_NAME"),
			SSLMode:         getEnv("DB_SSLMODE"),
			MaxOpenConns:    getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvAsInt("DB_MAX_IDLE_CONNS", 10),
			ConnMaxLifeTime: getEnvAsDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute),
		},

		JWT: JwtConfig{
			Secret:               getEnv("JWT_SECRET"),
			AccessTokenDuration:  accessDuration,
			RefreshTokenDuration: refreshDuration,
		},
	}

	return cfg, nil
}
