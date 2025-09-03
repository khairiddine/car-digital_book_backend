package routers

import (
	controllers "car_digital_book/controller"
	middleware "car_digital_book/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupSettingsRoutes(router *gin.Engine, controller *controllers.SettingsController) {
	// Apply AuthMiddleware to protect the settings routes
	auth := router.Group("/settings", middleware.AuthMiddleware())
	{
		auth.GET("/", controller.GetSettings)
		auth.PUT("/", controller.UpdateSettings)
		auth.GET("/notifications", controller.GetNotificationStatus)
		auth.PUT("/notifications", controller.UpdateNotificationStatus)
	}
}
