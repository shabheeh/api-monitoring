package config

import (
    "fmt"
    "log"
    "net"
    "net/url"

    "gorm.io/driver/sqlserver"
    "gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
    cfg := GetDatabaseConfig()

    if cfg.User == "" || cfg.Password == "" {
        log.Fatal("Database credentials are missing")
    }

    query := url.Values{}
    query.Add("database", cfg.Name)
    query.Add("encrypt", cfg.Encrypt)

    dsn := url.URL{
        Scheme: "sqlserver",
        User:   url.UserPassword(cfg.User, cfg.Password),
        Host:   net.JoinHostPort(cfg.Host, cfg.Port),
        RawQuery: query.Encode(),
    }

    db, err := gorm.Open(
        sqlserver.Open(dsn.String()),
        &gorm.Config{},
    )

    if err != nil {
        log.Fatal("Database connection failed:", err)
    }

    sqlDB, err := db.DB()
    if err != nil {
        log.Fatal("Failed to get database instance:", err)
    }

    if err := sqlDB.Ping(); err != nil {
        log.Fatal("Database ping failed:", err)
    }

    DB = db

    fmt.Println("SQL Server connected successfully")
}