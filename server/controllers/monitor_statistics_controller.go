
package controllers

import (
    "errors"
    "net/http"
    "strconv"

    "api-monitor/services"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

type MonitorStatisticsController struct {
    HealthCheckService *services.HealthCheckService
}

func NewMonitorStatisticsController(
    healthCheckService *services.HealthCheckService,
) *MonitorStatisticsController {
    return &MonitorStatisticsController{
        HealthCheckService: healthCheckService,
    }
}

func (c *MonitorStatisticsController) GetStatistics(ctx *gin.Context) {
    id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)

    if err != nil || id == 0 {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid monitor ID",
        })
        return
    }

    period := ctx.DefaultQuery("period", "24h")

    if period != "24h" &&
        period != "7d" &&
        period != "30d" &&
        period != "all" {

        ctx.JSON(http.StatusBadRequest, gin.H{
            "error": "Period must be 24h, 7d, 30d, or all",
        })
        return
    }

    stats, err := c.HealthCheckService.GetStatistics(
        ctx.Request.Context(),
        uint(id),
        period,
    )

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            ctx.JSON(http.StatusNotFound, gin.H{
                "error": "Monitor not found",
            })
            return
        }

        ctx.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to retrieve monitor statistics",
        })
        return
    }

    ctx.JSON(http.StatusOK, stats)
}
