package routers

import (
	controllers "car_digital_book/controller"

	"github.com/gin-gonic/gin"
)

func SetupNotificationRoutes(router *gin.Engine, notificationController *controllers.NotificationController) {
    notificationGroup := router.Group("/notifications")
    {
        notificationGroup.POST("/", notificationController.SendNotification)
    }
}