package routers

import (
    controllers "car_digital_book/controller"
    middleware "car_digital_book/middlewares"

    "github.com/gin-gonic/gin"
)

func SetupAppSettingsRoutes(router *gin.Engine, appSettingsController *controllers.AppSettingsController) {
    // GET for authenticated users
    auth := router.Group("/", middleware.AuthMiddleware())
    {
        auth.GET("/app-settings", appSettingsController.GetAppSettings)
    }

    // PUT for admins only
    admin := router.Group("/", middleware.AdminAuthMiddleware())
    {
        admin.PUT("/app-settings", appSettingsController.UpdateAppSettings)
    }
}