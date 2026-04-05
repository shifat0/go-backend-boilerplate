package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PORT        string
	DB_HOST     string
	DB_PORT     string
	DB_USER     string
	DB_PASSWORD string
	DB_NAME     string
}

var instance *Config

func LoadConfig() *Config {
	if instance != nil {
		return instance
	}

	if err := godotenv.Load(); err != nil {
		log.Println("Note: .env file not found, using system environment", err)
	}

	// 2. Map values to the struct one time
	instance = &Config{
		PORT:        getEnv("PORT"),
		DB_HOST:     getEnv("DB_HOST"),
		DB_PORT:     getEnv("DB_PORT"),
		DB_USER:     getEnv("DB_USER"),
		DB_PASSWORD: getEnv("DB_PASSWORD"),
		DB_NAME:     getEnv("DB_NAME"),
	}

	return instance
}

func getEnv(key string) string {
	value, ok := os.LookupEnv(key)

	if !ok {
		log.Println("Environment variable", key, "not found")
		return ""
	}

	return value
}
