package controllers

import (
    "errors"
    "net/http"
    "strconv"

    "api-monitor/services"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

type HealthCheckController struct {
    Service *services.HealthCheckService
}

func NewHealthCheckController(
    service *services.HealthCheckService,
) *HealthCheckController {
    return &HealthCheckController{
        Service: service,
    }
}

func (c *HealthCheckController) Check(ctx *gin.Context) {
    id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)

    if err != nil || id == 0 {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "message": "Invalid monitor ID",
        })
        return
    }

    check, err := c.Service.Check(
        ctx.Request.Context(),
        uint(id),
    )

    if errors.Is(err, gorm.ErrRecordNotFound) {
        ctx.JSON(http.StatusNotFound, gin.H{
            "message": "Monitor not found",
        })
        return
    }

    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{
            "message": "Failed to execute health check",
        })
        return
    }

    ctx.JSON(http.StatusOK, check)
}