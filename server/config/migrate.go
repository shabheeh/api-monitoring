package config

import (
    "api-monitor/models"
    "log"
)

func MigrateDatabase() {
    err := DB.AutoMigrate(
        &models.Monitor{},
        &models.MonitorCheck{},
    )

    if err != nil {
        log.Fatal("Database migration failed:", err)
    }

    err = DB.Exec(`
        IF NOT EXISTS (
            SELECT 1
            FROM sys.foreign_keys
            WHERE name = 'fk_monitor_checks_monitor'
        )
        BEGIN
            ALTER TABLE dbo.monitor_checks
            ADD CONSTRAINT fk_monitor_checks_monitor
            FOREIGN KEY (monitor_id)
            REFERENCES dbo.monitors(id)
            ON DELETE NO ACTION
            ON UPDATE NO ACTION;
        END
    `).Error

    if err != nil {
        log.Fatal("Foreign key migration failed:", err)
    }

    log.Println("Database migration completed")
}