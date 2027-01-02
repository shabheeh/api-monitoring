package models

import "time"

type MonitorCheck struct {
    ID             uint      `gorm:"primaryKey" json:"id"`
    MonitorID      uint      `gorm:"not null;index" json:"monitor_id"`
    StatusCode     int       `gorm:"not null;default:0" json:"status_code"`
    ResponseTimeMs int64     `gorm:"not null;default:0" json:"response_time_ms"`
    IsSuccess      bool      `gorm:"not null;default:false" json:"is_success"`
    ErrorMessage   string    `gorm:"type:nvarchar(max)" json:"error_message"`
    CheckedAt      time.Time `gorm:"not null" json:"checked_at"`

    Monitor Monitor `gorm:"foreignKey:MonitorID" json:"-"`
}

