package config

import (
    "log"
    "os"

    "github.com/joho/godotenv"
)

type AppConfig struct {
    Port string
}

type DatabaseConfig struct {
    Host     string
    Port     string
    User     string
    Password string
    Name     string
    Encrypt  string
}

func LoadConfig() {
    if err := godotenv.Load(); err != nil {
        log.Println(".env file not found; using environment variables")
    }
}

func GetAppConfig() AppConfig {
    return AppConfig{
        Port: getEnv("APP_PORT", "8080"),
    }
}

func GetDatabaseConfig() DatabaseConfig {
    return DatabaseConfig{
        Host:     getEnv("DB_HOST", "localhost"),
        Port:     getEnv("DB_PORT", "1433"),
        User:     getEnv("DB_USER", ""),
        Password: getEnv("DB_PASSWORD", ""),
        Name:     getEnv("DB_NAME", "api_monitor"),
        Encrypt:  getEnv("DB_ENCRYPT", "disable"),
    }
}

func getEnv(key, fallback string) string {
    value := os.Getenv(key)

    if value == "" {
        return fallback
    }

    return value
}