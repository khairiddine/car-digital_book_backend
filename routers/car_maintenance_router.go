package routers

import (
	controllers "car_digital_book/controller"
	middleware "car_digital_book/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupCarMaintenanceRoutes(router *gin.Engine, controller *controllers.CarMaintenanceController) {

	auth := router.Group("/vehicles", middleware.AuthMiddleware())
	{
		auth.POST("/:vehicleId/maintenances", controller.AddCarMaintenance)
		auth.GET("/:vehicleId/maintenances", controller.GetAllCarMaintenancesByVehicle)
        auth.GET("/:vehicleId/maintenances/active", controller.GetActiveCarMaintenances) 
	}

	auth = router.Group("/maintenances", middleware.AuthMiddleware())
	{
		auth.GET("/:maintenanceId", controller.GetCarMaintenanceByID)
		auth.PUT("/:maintenanceId", controller.UpdateCarMaintenance)
		auth.DELETE("/:maintenanceId", controller.SoftDeleteCarMaintenance)
	}
}
