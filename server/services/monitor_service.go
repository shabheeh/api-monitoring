package services

import (
    "context"
    "errors"
    "net/url"
    "strings"

    "api-monitor/models"
    "api-monitor/repositories"

    "gorm.io/gorm"
)

var (
    ErrMonitorNotFound = errors.New("monitor not found")
    ErrInvalidMonitor  = errors.New("invalid monitor data")
)

type MonitorService struct {
    Repo *repositories.MonitorRepository
}

func NewMonitorService(
    repo *repositories.MonitorRepository,
) *MonitorService {
    return &MonitorService{
        Repo: repo,
    }
}

func (s *MonitorService) Create(
    ctx context.Context,
    monitor *models.Monitor,
) error {
    if err := validateMonitor(monitor); err != nil {
        return err
    }

    return s.Repo.Create(ctx, monitor)
}

func (s *MonitorService) FindAll(
    ctx context.Context,
) ([]models.Monitor, error) {
    return s.Repo.FindAll(ctx)
}

func (s *MonitorService) FindByID(
    ctx context.Context,
    id uint,
) (*models.Monitor, error) {
    monitor, err := s.Repo.FindByID(ctx, id)

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, ErrMonitorNotFound
    }

    return monitor, err
}

func (s *MonitorService) Update(
    ctx context.Context,
    id uint,
    updated *models.Monitor,
) (*models.Monitor, error) {
    monitor, err := s.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }

    if err := validateMonitor(updated); err != nil {
        return nil, err
    }

    monitor.Name = updated.Name
    monitor.URL = updated.URL
    monitor.Method = updated.Method
    monitor.IntervalSeconds = updated.IntervalSeconds
    monitor.IsActive = updated.IsActive

    if err := s.Repo.Update(ctx, monitor); err != nil {
        return nil, err
    }

    return monitor, nil
}

func (s *MonitorService) Delete(
    ctx context.Context,
    id uint,
) error {
    _, err := s.FindByID(ctx, id)
    if err != nil {
        return err
    }

    return s.Repo.Delete(ctx, id)
}

func validateMonitor(monitor *models.Monitor) error {
    monitor.Name = strings.TrimSpace(monitor.Name)
    monitor.URL = strings.TrimSpace(monitor.URL)
    monitor.Method = strings.ToUpper(strings.TrimSpace(monitor.Method))

    if monitor.Name == "" || len(monitor.Name) > 150 {
        return ErrInvalidMonitor
    }

    parsedURL, err := url.ParseRequestURI(monitor.URL)
    if err != nil ||
        parsedURL.Host == "" ||
        (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
        return ErrInvalidMonitor
    }

    allowedMethods := map[string]bool{
        "GET":     true,
        "HEAD":    true,
        "POST":    true,
        "PUT":     true,
        "PATCH":   true,
        "DELETE":  true,
        "OPTIONS": true,
    }

    if !allowedMethods[monitor.Method] {
        return ErrInvalidMonitor
    }

    if monitor.IntervalSeconds < 10 || monitor.IntervalSeconds > 86400 {
        return ErrInvalidMonitor
    }

    return nil
}