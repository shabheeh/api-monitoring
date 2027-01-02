
package repositories

import (
	"context"

	"api-monitor/models"

	"gorm.io/gorm"
)

type DashboardRepository struct {
	DB *gorm.DB
}

func NewDashboardRepository(db *gorm.DB) *DashboardRepository {
	return &DashboardRepository{
		DB: db,
	}
}


func (r *DashboardRepository) GetSummary(
	ctx context.Context,
) (models.DashboardSummary, error) {

	var summary models.DashboardSummary

	var monitorCounts struct {
		TotalMonitors     int64 `gorm:"column:total_monitors"`
		ActiveMonitors    int64 `gorm:"column:active_monitors"`
		InactiveMonitors int64 `gorm:"column:inactive_monitors"`
		HealthyMonitors   int64 `gorm:"column:healthy_monitors"`
		UnhealthyMonitors int64 `gorm:"column:unhealthy_monitors"`
		UnknownMonitors   int64 `gorm:"column:unknown_monitors"`
	}

	err := r.DB.WithContext(ctx).Raw(`
		WITH LatestChecks AS (
			SELECT
				mc.monitor_id,
				mc.is_success,
				mc.checked_at,
				ROW_NUMBER() OVER (
					PARTITION BY mc.monitor_id
					ORDER BY mc.checked_at DESC, mc.id DESC
				) AS row_num
			FROM dbo.monitor_checks mc
		)
		SELECT
			COUNT_BIG(m.id) AS total_monitors,

			COALESCE(SUM(CASE
				WHEN m.is_active = 1 THEN 1 ELSE 0
			END), 0) AS active_monitors,

			COALESCE(SUM(CASE
				WHEN m.is_active = 0 THEN 1 ELSE 0
			END), 0) AS inactive_monitors,

			COALESCE(SUM(CASE
				WHEN m.is_active = 1
					AND lc.checked_at IS NOT NULL
					AND lc.checked_at >= DATEADD(
						SECOND, -(m.interval_seconds * 2),
						SYSDATETIMEOFFSET()
					)
					AND lc.is_success = 1
				THEN 1 ELSE 0
			END), 0) AS healthy_monitors,

			COALESCE(SUM(CASE
				WHEN m.is_active = 1
					AND lc.checked_at IS NOT NULL
					AND lc.checked_at >= DATEADD(
						SECOND, -(m.interval_seconds * 2),
						SYSDATETIMEOFFSET()
					)
					AND lc.is_success = 0
				THEN 1 ELSE 0
			END), 0) AS unhealthy_monitors,

			COALESCE(SUM(CASE
				WHEN m.is_active = 1
					AND (
						lc.checked_at IS NULL
						OR lc.checked_at < DATEADD(
							SECOND, -(m.interval_seconds * 2),
							SYSDATETIMEOFFSET()
						)
					)
				THEN 1 ELSE 0
			END), 0) AS unknown_monitors

		FROM dbo.monitors m
		LEFT JOIN LatestChecks lc
			ON lc.monitor_id = m.id
			AND lc.row_num = 1
	`).Scan(&monitorCounts).Error

	if err != nil {
		return summary, err
	}

	var performance struct {
		TotalChecks         int64   `gorm:"column:total_checks_24h"`
		SuccessfulChecks    int64   `gorm:"column:successful_checks_24h"`
		FailedChecks        int64   `gorm:"column:failed_checks_24h"`
		AverageResponseTime float64 `gorm:"column:average_response_time_ms"`
	}

	err = r.DB.WithContext(ctx).Raw(`
		SELECT
			COUNT_BIG(*) AS total_checks_24h,

			COALESCE(SUM(CASE
				WHEN mc.is_success = 1
					THEN CAST(1 AS BIGINT)
				ELSE CAST(0 AS BIGINT)
			END), 0) AS successful_checks_24h,

			COALESCE(SUM(CASE
				WHEN mc.is_success = 0
					THEN CAST(1 AS BIGINT)
				ELSE CAST(0 AS BIGINT)
			END), 0) AS failed_checks_24h,

			COALESCE(AVG(CASE
				WHEN mc.status_code > 0
					THEN CAST(mc.response_time_ms AS FLOAT)
			END), 0) AS average_response_time_ms

		FROM dbo.monitor_checks mc
		INNER JOIN dbo.monitors m
			ON m.id = mc.monitor_id
		WHERE m.is_active = 1
			AND mc.checked_at >= DATEADD(
				HOUR, -24, SYSDATETIMEOFFSET()
			)
	`).Scan(&performance).Error

	if err != nil {
		return summary, err
	}

	summary.TotalMonitors = monitorCounts.TotalMonitors
	summary.ActiveMonitors = monitorCounts.ActiveMonitors
	summary.InactiveMonitors = monitorCounts.InactiveMonitors
	summary.HealthyMonitors = monitorCounts.HealthyMonitors
	summary.UnhealthyMonitors = monitorCounts.UnhealthyMonitors
	summary.UnknownMonitors = monitorCounts.UnknownMonitors

	summary.TotalChecks24h = performance.TotalChecks
	summary.SuccessfulChecks24h = performance.SuccessfulChecks
	summary.FailedChecks24h = performance.FailedChecks
	summary.AverageResponseTimeMs = performance.AverageResponseTime

	return summary, nil
}


func (r *DashboardRepository) GetMonitorStatuses(
	ctx context.Context,
) ([]models.MonitorStatus, error) {

	var monitors []models.MonitorStatus

	err := r.DB.WithContext(ctx).Raw(`
		WITH LatestChecks AS (
			SELECT
				mc.monitor_id,
				mc.status_code,
				mc.response_time_ms,
				mc.is_success,
				mc.error_message,
				mc.checked_at,
				ROW_NUMBER() OVER (
					PARTITION BY mc.monitor_id
					ORDER BY mc.checked_at DESC, mc.id DESC
				) AS row_num
			FROM dbo.monitor_checks mc
		)
		SELECT
			m.id AS monitor_id,
			m.name,
			m.url,
			m.method,
			m.interval_seconds,
			m.is_active,

			CASE
				WHEN m.is_active = 0 THEN 'inactive'
				WHEN lc.checked_at IS NULL THEN 'unknown'
				WHEN lc.checked_at < DATEADD(
					SECOND,
					-(m.interval_seconds * 2),
					SYSDATETIMEOFFSET()
				) THEN 'unknown'
				WHEN lc.is_success = 1 THEN 'healthy'
				ELSE 'unhealthy'
			END AS status,

			lc.checked_at AS last_checked_at,
			COALESCE(lc.status_code, 0) AS last_status_code,
			COALESCE(lc.response_time_ms, 0) AS last_response_time,
			COALESCE(lc.error_message, '') AS last_error_message

		FROM dbo.monitors m
		LEFT JOIN LatestChecks lc
			ON lc.monitor_id = m.id
			AND lc.row_num = 1
		ORDER BY m.id DESC
	`).Scan(&monitors).Error

	return monitors, err
}

func (r *DashboardRepository) GetRecentFailures(
	ctx context.Context,
) ([]models.RecentFailure, error) {

	var failures []models.RecentFailure

	err := r.DB.WithContext(ctx).Raw(`
		SELECT TOP (10)
			mc.id,
			mc.monitor_id,
			m.name AS monitor_name,
			m.url,
			mc.status_code,
			mc.response_time_ms,
			COALESCE(mc.error_message, '') AS error_message,
			mc.checked_at

		FROM dbo.monitor_checks mc
		INNER JOIN dbo.monitors m
			ON m.id = mc.monitor_id
		WHERE mc.is_success = 0
			AND mc.checked_at >= DATEADD(
				HOUR, -24, SYSDATETIMEOFFSET()
			)
		ORDER BY mc.checked_at DESC, mc.id DESC
	`).Scan(&failures).Error

	return failures, err
}
