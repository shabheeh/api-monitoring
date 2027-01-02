
package models

type MonitorStatistics struct {
    MonitorID              uint    `json:"monitor_id"`
    Period                 string  `json:"period"`
    TotalChecks            int64   `json:"total_checks"`
    SuccessfulChecks       int64   `json:"successful_checks"`
    FailedChecks           int64   `json:"failed_checks"`
    UptimePercentage       float64 `json:"uptime_percentage"`
    FailurePercentage      float64 `json:"failure_percentage"`
    AverageResponseTimeMs  float64 `json:"average_response_time_ms"`
    MinResponseTimeMs      int64   `json:"min_response_time_ms"`
    MaxResponseTimeMs      int64   `json:"max_response_time_ms"`
}
