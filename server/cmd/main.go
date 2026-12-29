package main

import (
    "api-monitor/config"
    "api-monitor/routes"

    "github.com/gin-gonic/gin"
)

func main() {
    config.LoadConfig()
    config.ConnectDatabase()

    config.MigrateDatabase()

    router := gin.Default()

    routes.RegisterRoutes(router)

    appConfig := config.GetAppConfig()

    router.Run(":" + appConfig.Port)
}