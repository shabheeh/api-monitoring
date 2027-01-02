
package routes

import (
	"api-monitor/config"
	"api-monitor/controllers"
	"api-monitor/repositories"
	"api-monitor/services"

	"github.com/gin-gonic/gin"
)

func RegisterDashboardRoutes(router *gin.Engine) {
	dashboardRepo := repositories.NewDashboardRepository(config.DB)
	dashboardService := services.NewDashboardService(dashboardRepo)
	dashboardController := controllers.NewDashboardController(dashboardService)

	dashboard := router.Group("/api/dashboard")
	{
		dashboard.GET("/summary", dashboardController.GetSummary)
		dashboard.GET("/monitors", dashboardController.GetMonitorStatuses)
		dashboard.GET("/recent-failures", dashboardController.GetRecentFailures)
	}
}
