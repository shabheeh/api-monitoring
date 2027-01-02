
package services

import (
    "context"
    "log"
    "sync"
    "time"

    "api-monitor/repositories"
)

type MonitorScheduler struct {
    MonitorRepo        *repositories.MonitorRepository
    HealthCheckService *HealthCheckService
    WorkerCount        int
}

func NewMonitorScheduler(
    monitorRepo *repositories.MonitorRepository,
    healthCheckService *HealthCheckService,
) *MonitorScheduler {
    return &MonitorScheduler{
        MonitorRepo:        monitorRepo,
        HealthCheckService: healthCheckService,
        WorkerCount:        4,
    }
}

func (s *MonitorScheduler) Start(ctx context.Context) {
    ticker := time.NewTicker(5 * time.Second)
    defer ticker.Stop()

    log.Println("Monitor scheduler started")

    s.scheduleChecks(ctx)

    for {
        select {
        case <-ctx.Done():
            log.Println("Monitor scheduler stopped")
            return

        case <-ticker.C:
            s.scheduleChecks(ctx)
        }
    }
}

func (s *MonitorScheduler) scheduleChecks(ctx context.Context) {
    monitors, err := s.MonitorRepo.FindDueMonitors(ctx)
    if err != nil {
        log.Println("Failed to fetch due monitors:", err)
        return
    }

    if len(monitors) == 0 {
        return
    }

    workerCount := s.WorkerCount
    if workerCount < 1 {
        workerCount = 1
    }

    if workerCount > len(monitors) {
        workerCount = len(monitors)
    }

    jobs := make(chan uint, len(monitors))

    var wg sync.WaitGroup

    for i := 1; i <= workerCount; i++ {
        wg.Add(1)

        go func(workerID int) {
            defer wg.Done()

            for monitorID := range jobs {
                if ctx.Err() != nil {
                    return
                }

                checkCtx, cancel := context.WithTimeout(
                    ctx,
                    15*time.Second,
                )

                _, err := s.HealthCheckService.Check(
                    checkCtx,
                    monitorID,
                )

                cancel()

                if err != nil {
                    log.Printf(
                        "Worker %d: monitor %d failed: %v",
                        workerID,
                        monitorID,
                        err,
                    )
                    continue
                }

                log.Printf(
                    "Worker %d: monitor %d checked successfully",
                    workerID,
                    monitorID,
                )
            }
        }(i)
    }

    for _, monitor := range monitors {
        select {
        case <-ctx.Done():
            close(jobs)
            wg.Wait()
            return

        case jobs <- monitor.ID:
        }
    }

    close(jobs)
    wg.Wait()
}
