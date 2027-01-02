package services

import (
    "context"
    "errors"
    "net/http"
    "time"

    "api-monitor/models"
    "api-monitor/repositories"
)

type HealthCheckService struct {
    MonitorRepo *repositories.MonitorRepository
    CheckRepo   *repositories.MonitorCheckRepository
    HTTPClient  *http.Client
}

func NewHealthCheckService(
    monitorRepo *repositories.MonitorRepository,
    checkRepo *repositories.MonitorCheckRepository,
) *HealthCheckService {
    return &HealthCheckService{
        MonitorRepo: monitorRepo,
        CheckRepo:   checkRepo,
        HTTPClient: &http.Client{
            Timeout: 10 * time.Second,
            CheckRedirect: func(req *http.Request, via []*http.Request) error {
                if len(via) >= 10 {
                    return errors.New("too many redirects")
                }
                return nil
            },
        },
    }
}

func (s *HealthCheckService) Check(
    ctx context.Context,
    monitorID uint,
) (*models.MonitorCheck, error) {

    monitor, err := s.MonitorRepo.FindByID(ctx, monitorID)
    if err != nil {
        return nil, err
    }

    req, err := http.NewRequestWithContext(
        ctx,
        monitor.Method,
        monitor.URL,
        nil,
    )

    if err != nil {
        return nil, err
    }

    startTime := time.Now()

    response, requestErr := s.HTTPClient.Do(req)

    responseTime := time.Since(startTime).Milliseconds()

    check := &models.MonitorCheck{
        MonitorID:      monitor.ID,
        ResponseTimeMs: responseTime,
        CheckedAt:      time.Now(),
    }

    if requestErr != nil {
        check.IsSuccess = false
        check.ErrorMessage = requestErr.Error()
    } else {
        defer response.Body.Close()

        check.StatusCode = response.StatusCode
        check.IsSuccess = response.StatusCode >= 200 &&
            response.StatusCode < 300
    }

    if err := s.CheckRepo.Create(ctx, check); err != nil {
        return nil, err
    }

    return check, nil
}


func (s *HealthCheckService) GetHistory(
    ctx context.Context,
    monitorID uint,
    filter repositories.CheckHistoryFilter,
) ([]models.MonitorCheck, int64, error) {

    _, err := s.MonitorRepo.FindByID(ctx, monitorID)
    if err != nil {
        return nil, 0, err
    }

    return s.CheckRepo.ListHistory(ctx, monitorID, filter)
}


func (s *HealthCheckService) GetStatistics(
    ctx context.Context,
    monitorID uint,
    period string,
) (*models.MonitorStatistics, error) {

    _, err := s.MonitorRepo.FindByID(ctx, monitorID)
    if err != nil {
        return nil, err
    }

    var since *time.Time

    now := time.Now()

    switch period {
    case "24h":
        start := now.Add(-24 * time.Hour)
        since = &start

    case "7d":
        start := now.Add(-7 * 24 * time.Hour)
        since = &start

    case "30d":
        start := now.Add(-30 * 24 * time.Hour)
        since = &start

    case "all":
    
    default:
        return nil, errors.New("invalid statistics period")
    }

    stats, err := s.CheckRepo.GetStatistics(
        ctx,
        monitorID,
        since,
    )
    if err != nil {
        return nil, err
    }

    stats.MonitorID = monitorID
    stats.Period = period

    if stats.TotalChecks > 0 {
        stats.UptimePercentage =
            float64(stats.SuccessfulChecks) /
                float64(stats.TotalChecks) * 100

        stats.FailurePercentage =
            float64(stats.FailedChecks) /
                float64(stats.TotalChecks) * 100
    }

    return &stats, nil
}

