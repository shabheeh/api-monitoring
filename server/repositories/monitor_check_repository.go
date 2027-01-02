package repositories

import (
	"context"
    "time"

	"api-monitor/models"

	"gorm.io/gorm"
)

type CheckHistoryFilter struct {
	Status     string
	StatusCode int
	Limit      int
	Offset     int
}

type MonitorCheckRepository struct {
	DB *gorm.DB
}

func NewMonitorCheckRepository(db *gorm.DB) *MonitorCheckRepository {
	return &MonitorCheckRepository{
		DB: db,
	}
}

func (r *MonitorCheckRepository) Create(
	ctx context.Context,
	check *models.MonitorCheck,
) error {
	return r.DB.WithContext(ctx).Create(check).Error
}

func (r *MonitorCheckRepository) FindByMonitorID(
	ctx context.Context,
	monitorID uint,
) ([]models.MonitorCheck, error) {
	var checks []models.MonitorCheck

	err := r.DB.WithContext(ctx).
		Where("monitor_id = ?", monitorID).
		Order("checked_at DESC").
		Find(&checks).Error

	return checks, err
}

func (r *MonitorCheckRepository) FindLatestByMonitorID(
	ctx context.Context,
	monitorID uint,
) (*models.MonitorCheck, error) {

	var check models.MonitorCheck

	err := r.DB.WithContext(ctx).
		Where("monitor_id = ?", monitorID).
		Order("checked_at DESC").
		First(&check).Error

	if err != nil {
		return nil, err
	}

	return &check, nil
}

func (r *MonitorRepository) FindDueMonitors(
	ctx context.Context,
) ([]models.Monitor, error) {

	var monitors []models.Monitor

	err := r.DB.WithContext(ctx).Raw(`
        SELECT m.*
        FROM dbo.monitors m
        LEFT JOIN (
            SELECT
                monitor_id,
                MAX(checked_at) AS last_checked_at
            FROM dbo.monitor_checks
            GROUP BY monitor_id
        ) mc ON mc.monitor_id = m.id
        WHERE
            m.is_active = 1
            AND (
                mc.last_checked_at IS NULL
                OR DATEADD(
                    SECOND,
                    m.interval_seconds,
                    mc.last_checked_at
                ) <= SYSDATETIMEOFFSET()
            )
    `).Scan(&monitors).Error

	return monitors, err
}

func (r *MonitorCheckRepository) ListHistory(
	ctx context.Context,
	monitorID uint,
	filter CheckHistoryFilter,
) ([]models.MonitorCheck, int64, error) {

	var checks []models.MonitorCheck
	var total int64

	query := r.DB.WithContext(ctx).
		Model(&models.MonitorCheck{}).
		Where("monitor_id = ?", monitorID)

	if filter.Status == "success" {
		query = query.Where("is_success = ?", true)
	}

	if filter.Status == "failed" {
		query = query.Where("is_success = ?", false)
	}

	if filter.StatusCode > 0 {
		query = query.Where("status_code = ?", filter.StatusCode)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Order("checked_at DESC").
		Order("id DESC").
		Limit(filter.Limit).
		Offset(filter.Offset).
		Find(&checks).Error

	if err != nil {
		return nil, 0, err
	}

	return checks, total, nil
}

func (r *MonitorCheckRepository) GetStatistics(
	ctx context.Context,
	monitorID uint,
	since *time.Time,
) (models.MonitorStatistics, error) {

	var stats models.MonitorStatistics

	query := r.DB.WithContext(ctx).
		Table("dbo.monitor_checks").
		Select(`
            COUNT_BIG(*) AS total_checks,

            COALESCE(
                SUM(CASE WHEN is_success = 1
                    THEN CAST(1 AS BIGINT)
                    ELSE CAST(0 AS BIGINT)
                END),
                0
            ) AS successful_checks,

            COALESCE(
                SUM(CASE WHEN is_success = 0
                    THEN CAST(1 AS BIGINT)
                    ELSE CAST(0 AS BIGINT)
                END),
                0
            ) AS failed_checks,

            COALESCE(
                AVG(CASE WHEN status_code > 0
                    THEN CAST(response_time_ms AS FLOAT)
                END),
                0
            ) AS average_response_time_ms,

            COALESCE(
                MIN(CASE WHEN status_code > 0
                    THEN response_time_ms
                END),
                0
            ) AS min_response_time_ms,

            COALESCE(
                MAX(CASE WHEN status_code > 0
                    THEN response_time_ms
                END),
                0
            ) AS max_response_time_ms
        `).
		Where("monitor_id = ?", monitorID)

	if since != nil {
		query = query.Where("checked_at >= ?", *since)
	}

	err := query.Scan(&stats).Error

	return stats, err
}
