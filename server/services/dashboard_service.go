
package services

import (
	"context"

	"api-monitor/models"
	"api-monitor/repositories"
)

type DashboardService struct {
	DashboardRepo *repositories.DashboardRepository
}

func NewDashboardService(
	dashboardRepo *repositories.DashboardRepository,
) *DashboardService {
	return &DashboardService{
		DashboardRepo: dashboardRepo,
	}
}

func (s *DashboardService) GetSummary(
	ctx context.Context,
) (*models.DashboardSummary, error) {

	summary, err := s.DashboardRepo.GetSummary(ctx)
	if err != nil {
		return nil, err
	}

	if summary.TotalChecks24h > 0 {
		summary.OverallUptimePercentage =
			float64(summary.SuccessfulChecks24h) /
				float64(summary.TotalChecks24h) * 100
	}

	return &summary, nil
}

func (s *DashboardService) GetMonitorStatuses(
	ctx context.Context,
) ([]models.MonitorStatus, error) {

	return s.DashboardRepo.GetMonitorStatuses(ctx)
}

func (s *DashboardService) GetRecentFailures(
	ctx context.Context,
) ([]models.RecentFailure, error) {

	return s.DashboardRepo.GetRecentFailures(ctx)
}
