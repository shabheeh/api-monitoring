package controllers

import (
    "errors"
    "net/http"
    "strconv"

    "api-monitor/models"
    "api-monitor/services"

    "github.com/gin-gonic/gin"
)

type MonitorController struct {
    Service *services.MonitorService
}

func NewMonitorController(
    service *services.MonitorService,
) *MonitorController {
    return &MonitorController{
        Service: service,
    }
}

func (c *MonitorController) Create(ctx *gin.Context) {
    var monitor models.Monitor

    if err := ctx.ShouldBindJSON(&monitor); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "message": "Invalid request body",
        })
        return
    }

    if err := c.Service.Create(ctx.Request.Context(), &monitor); err != nil {
        if errors.Is(err, services.ErrInvalidMonitor) {
            ctx.JSON(http.StatusBadRequest, gin.H{
                "message": "Invalid monitor data",
            })
            return
        }

        ctx.JSON(http.StatusInternalServerError, gin.H{
            "message": "Failed to create monitor",
        })
        return
    }

    ctx.JSON(http.StatusCreated, monitor)
}

func (c *MonitorController) FindAll(ctx *gin.Context) {
    monitors, err := c.Service.FindAll(ctx.Request.Context())

    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{
            "message": "Failed to retrieve monitors",
        })
        return
    }

    ctx.JSON(http.StatusOK, monitors)
}

func (c *MonitorController) FindByID(ctx *gin.Context) {
    id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)

    if err != nil || id == 0 {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "message": "Invalid monitor ID",
        })
        return
    }

    monitor, err := c.Service.FindByID(
        ctx.Request.Context(),
        uint(id),
    )

    if errors.Is(err, services.ErrMonitorNotFound) {
        ctx.JSON(http.StatusNotFound, gin.H{
            "message": "Monitor not found",
        })
        return
    }

    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{
            "message": "Failed to retrieve monitor",
        })
        return
    }

    ctx.JSON(http.StatusOK, monitor)
}

func (c *MonitorController) Update(ctx *gin.Context) {
    id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)

    if err != nil || id == 0 {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "message": "Invalid monitor ID",
        })
        return
    }

    var updated models.Monitor

    if err := ctx.ShouldBindJSON(&updated); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "message": "Invalid request body",
        })
        return
    }

    monitor, err := c.Service.Update(
        ctx.Request.Context(),
        uint(id),
        &updated,
    )

    if errors.Is(err, services.ErrMonitorNotFound) {
        ctx.JSON(http.StatusNotFound, gin.H{
            "message": "Monitor not found",
        })
        return
    }

    if errors.Is(err, services.ErrInvalidMonitor) {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "message": "Invalid monitor data",
        })
        return
    }

    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{
            "message": "Failed to update monitor",
        })
        return
    }

    ctx.JSON(http.StatusOK, monitor)
}

func (c *MonitorController) Delete(ctx *gin.Context) {
    id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)

    if err != nil || id == 0 {
        ctx.JSON(http.StatusBadRequest, gin.H{
            "message": "Invalid monitor ID",
        })
        return
    }

    err = c.Service.Delete(ctx.Request.Context(), uint(id))

    if errors.Is(err, services.ErrMonitorNotFound) {
        ctx.JSON(http.StatusNotFound, gin.H{
            "message": "Monitor not found",
        })
        return
    }

    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{
            "message": "Failed to delete monitor",
        })
        return
    }

    ctx.Status(http.StatusNoContent)
}