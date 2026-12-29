package routes

import (
    "api-monitor/config"
    "api-monitor/controllers"
    "api-monitor/repositories"
    "api-monitor/services"

    "github.com/gin-gonic/gin"
)

func RegisterMonitorRoutes(router *gin.Engine) {
    monitorRepo := repositories.NewMonitorRepository(config.DB)
    monitorService := services.NewMonitorService(monitorRepo)
    monitorController := controllers.NewMonitorController(monitorService)

    monitors := router.Group("/api/monitors")
    {
        monitors.POST("", monitorController.Create)
        monitors.GET("", monitorController.FindAll)
        monitors.GET("/:id", monitorController.FindByID)
        monitors.PUT("/:id", monitorController.Update)
        monitors.DELETE("/:id", monitorController.Delete)
    }
}