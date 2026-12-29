package models

import "time"

type Monitor struct {
    ID              uint      `gorm:"primaryKey" json:"id"`
    Name            string    `gorm:"type:nvarchar(150);not null" json:"name"`
    URL             string    `gorm:"type:nvarchar(2048);not null" json:"url"`
    Method          string    `gorm:"type:varchar(10);not null;default:GET" json:"method"`
    IntervalSeconds int       `gorm:"not null;default:60" json:"interval_seconds"`
    IsActive        bool      `gorm:"not null;default:true" json:"is_active"`
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}