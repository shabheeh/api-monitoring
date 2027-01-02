package routes

import (
	"api-monitor/config"
	"api-monitor/controllers"
	"api-monitor/repositories"
	"api-monitor/services"
	"context"
	"log"

	"github.com/gin-gonic/gin"
)

func RegisterMonitorRoutes(router *gin.Engine) {
	monitorRepo := repositories.NewMonitorRepository(config.DB)
	monitorService := services.NewMonitorService(monitorRepo)
	monitorController := controllers.NewMonitorController(monitorService)

	checkRepo := repositories.NewMonitorCheckRepository(config.DB)
	healthCheckService := services.NewHealthCheckService(
		monitorRepo,
		checkRepo,
	)

	healthCheckController := controllers.NewHealthCheckController(
		healthCheckService,
	)

	scheduler := services.NewMonitorScheduler(
		monitorRepo,
		healthCheckService,
	)

	monitorCheckController := controllers.NewMonitorCheckController(
		healthCheckService,
	)

	statisticsController := controllers.NewMonitorStatisticsController(
    healthCheckService,
)

	go scheduler.Start(context.Background())

	log.Println("Automatic monitoring initialized")

	monitors := router.Group("/api/monitors")
	{
		monitors.POST("", monitorController.Create)
		monitors.GET("", monitorController.FindAll)
		monitors.GET("/:id", monitorController.FindByID)
		monitors.PUT("/:id", monitorController.Update)
		monitors.DELETE("/:id", monitorController.Delete)

		monitors.POST("/:id/check", healthCheckController.Check)
		monitors.GET("/:id/checks", monitorCheckController.GetHistory)
		monitors.GET("/:id/stats", statisticsController.GetStatistics)
	}
}
