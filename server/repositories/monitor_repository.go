package repositories

import (
    "context"

    "api-monitor/models"

    "gorm.io/gorm"
)

type MonitorRepository struct {
    DB *gorm.DB
}

func NewMonitorRepository(db *gorm.DB) *MonitorRepository {
    return &MonitorRepository{
        DB: db,
    }
}

func (r *MonitorRepository) Create(
    ctx context.Context,
    monitor *models.Monitor,
) error {
    return r.DB.WithContext(ctx).Create(monitor).Error
}

func (r *MonitorRepository) FindAll(
    ctx context.Context,
) ([]models.Monitor, error) {
    var monitors []models.Monitor

    err := r.DB.WithContext(ctx).
        Order("created_at DESC").
        Find(&monitors).Error

    return monitors, err
}

func (r *MonitorRepository) FindByID(
    ctx context.Context,
    id uint,
) (*models.Monitor, error) {
    var monitor models.Monitor

    err := r.DB.WithContext(ctx).
        First(&monitor, id).Error

    if err != nil {
        return nil, err
    }

    return &monitor, nil
}

func (r *MonitorRepository) Update(
    ctx context.Context,
    monitor *models.Monitor,
) error {
    return r.DB.WithContext(ctx).Save(monitor).Error
}

func (r *MonitorRepository) Delete(
    ctx context.Context,
    id uint,
) error {
    return r.DB.WithContext(ctx).
        Delete(&models.Monitor{}, id).Error
}