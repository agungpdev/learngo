// Package config
package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string
	DB      DBConfig
}

type DBConfig struct {
	DBUser     string
	DBPassword string
	DBHost     string
	DBPort     string
	DBName     string
}

func env(key string, fallback string) string {
	val, exist := os.LookupEnv(key)
	if !exist {
		return fallback
	}
	return val
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Error loading .env file")
	}

	return &Config{
		AppPort: env("APP_PORT", "3030"),
		DB: DBConfig{
			DBUser:     env("DB_USER", "postgres"),
			DBPassword: env("DB_PASSWORD", ""),
			DBHost:     env("DB_HOST", "localhost"),
			DBPort:     env("DB_PORT", "5432"),
			DBName:     env("DB_NAME", "postgres"),
		},
	}

}
