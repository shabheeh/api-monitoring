
package models

import "time"

type DashboardSummary struct {
	TotalMonitors             int64   `json:"total_monitors"`
	ActiveMonitors            int64   `json:"active_monitors"`
	InactiveMonitors          int64   `json:"inactive_monitors"`
	HealthyMonitors           int64   `json:"healthy_monitors"`
	UnhealthyMonitors         int64   `json:"unhealthy_monitors"`
	UnknownMonitors           int64   `json:"unknown_monitors"`
	TotalChecks24h            int64   `json:"total_checks_24h"`
	SuccessfulChecks24h       int64   `json:"successful_checks_24h"`
	FailedChecks24h           int64   `json:"failed_checks_24h"`
	OverallUptimePercentage   float64 `json:"overall_uptime_percentage"`
	AverageResponseTimeMs     float64 `json:"average_response_time_ms"`
}

type MonitorStatus struct {
	MonitorID        uint       `json:"monitor_id"`
	Name             string     `json:"name"`
	URL              string     `json:"url"`
	Method           string     `json:"method"`
	IntervalSeconds  int        `json:"interval_seconds"`
	IsActive         bool       `json:"is_active"`
	Status           string     `json:"status"`
	LastCheckedAt    *time.Time `json:"last_checked_at"`
	LastStatusCode   int        `json:"last_status_code"`
	LastResponseTime int64      `json:"last_response_time_ms"`
	LastErrorMessage string     `json:"last_error_message"`
}

type RecentFailure struct {
	ID              uint      `json:"id"`
	MonitorID       uint      `json:"monitor_id"`
	MonitorName     string    `json:"monitor_name"`
	URL             string    `json:"url"`
	StatusCode      int       `json:"status_code"`
	ResponseTimeMs  int64     `json:"response_time_ms"`
	ErrorMessage    string    `json:"error_message"`
	CheckedAt       time.Time `json:"checked_at"`
}
