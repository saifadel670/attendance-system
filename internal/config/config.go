package config

import (
	"log"
	"os"
	"strconv"
	"time"
	"github.com/joho/godotenv"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	JWT      JWTConfig
}

type AppConfig struct {
	Host string
	Port string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

type JWTConfig struct {
	Secret     string
	ExpireTime time.Duration
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("No .env file found")
	}
	
	return &Config{
		App: AppConfig{
			Host: getEnv("APP_HOST"),
			Port: getEnv("APP_PORT"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST"),
			Port:     getEnv("DB_PORT"),
			User:     getEnv("DB_USER"),
			Password: getEnv("DB_PASSWORD"),
			Name:     getEnv("DB_NAME"),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET"),
			ExpireTime: func() time.Duration {
				hourStr := getEnv("JWT_EXPIRE_HOUR")
				hours, err := strconv.Atoi(hourStr)
				if err != nil {
					log.Fatalf("Invalid duration for %s", "JWT_EXPIRE_HOUR")
				}
				return time.Duration(hours) * time.Hour
			}(),
		},
	}
}

func getEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("Environment variable %s is required", key)
	}
	return value
}
