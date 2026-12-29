package config

import (
    "api-monitor/models"
    "log"
)

func MigrateDatabase() {
    err := DB.AutoMigrate(
        &models.Monitor{},
    )

    if err != nil {
        log.Fatal("Database migration failed:", err)
    }

    log.Println("Database migration completed")
}