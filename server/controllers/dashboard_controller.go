
package controllers

import (
	"net/http"

	"api-monitor/services"

	"github.com/gin-gonic/gin"
)

type DashboardController struct {
	DashboardService *services.DashboardService
}

func NewDashboardController(
	dashboardService *services.DashboardService,
) *DashboardController {
	return &DashboardController{
		DashboardService: dashboardService,
	}
}

func (c *DashboardController) GetSummary(ctx *gin.Context) {
	summary, err := c.DashboardService.GetSummary(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve dashboard summary",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": summary,
	})
}

func (c *DashboardController) GetMonitorStatuses(ctx *gin.Context) {
	monitors, err := c.DashboardService.GetMonitorStatuses(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve monitor statuses",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": monitors,
	})
}

func (c *DashboardController) GetRecentFailures(ctx *gin.Context) {
	failures, err := c.DashboardService.GetRecentFailures(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve recent failures",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": failures,
	})
}
