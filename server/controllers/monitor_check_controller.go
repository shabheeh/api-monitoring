
package controllers

import (
    "errors"
    "net/http"
    "strconv"

    "api-monitor/repositories"
    "api-monitor/services"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

type MonitorCheckController struct {
    HealthCheckService *services.HealthCheckService
}

func NewMonitorCheckController(
    healthCheckService *services.HealthCheckService,
) *MonitorCheckController {
    return &MonitorCheckController{
        HealthCheckService: healthCheckService,
    }
}

func (c *MonitorCheckController) GetHistory(ctx *gin.Context) {
    // Parse monitor ID.
    id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
    if err != nil || id == 0 {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid monitor ID",
        })
        return
    }

    filter := repositories.CheckHistoryFilter{
        Limit:  20,
        Offset: 0,
    }

    // Parse limit.
    if value := ctx.Query("limit"); value != "" {
        limit, err := strconv.Atoi(value)
        if err != nil || limit < 1 || limit > 100 {
            ctx.JSON(http.StatusBadRequest, gin.H{
                "error": "Limit must be between 1 and 100",
            })
            return
        }

        filter.Limit = limit
    }

    // Parse offset.
    if value := ctx.Query("offset"); value != "" {
        offset, err := strconv.Atoi(value)
        if err != nil || offset < 0 {
            ctx.JSON(http.StatusBadRequest, gin.H{
                "error": "Offset must be zero or greater",
            })
            return
        }

        filter.Offset = offset
    }

    // Parse status.
    status := ctx.Query("status")

    if status != "" && status != "success" && status != "failed" {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "error": "Status must be success or failed",
        })
        return
    }

    filter.Status = status

    // Parse HTTP status code.
    if value := ctx.Query("status_code"); value != "" {
        statusCode, err := strconv.Atoi(value)

        if err != nil || statusCode < 100 || statusCode > 599 {
            ctx.JSON(http.StatusBadRequest, gin.H{
                "error": "Invalid HTTP status code",
            })
            return
        }

        filter.StatusCode = statusCode
    }

    checks, total, err := c.HealthCheckService.GetHistory(
        ctx.Request.Context(),
        uint(id),
        filter,
    )

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            ctx.JSON(http.StatusNotFound, gin.H{
                "error": "Monitor not found",
            })
            return
        }

        ctx.JSON(http.StatusInternalServerError, gin.H{
            "error": "Failed to retrieve monitor history",
        })
        return
    }

    ctx.JSON(http.StatusOK, gin.H{
        "data": checks,
        "pagination": gin.H{
            "total":  total,
            "limit":  filter.Limit,
            "offset": filter.Offset,
        },
    })
}
