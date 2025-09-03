package routers

import (
	controllers "car_digital_book/controller"
	middleware "car_digital_book/middlewares"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupAdminRoutes(router *gin.Engine, adminController *controllers.AdminController, authController *controllers.AuthController, carController *controllers.CarController,carMaintenanceController *controllers.CarMaintenanceController) {
	admin := router.Group("/admin")
	{
		// Admin login endpoint (no middleware)
		admin.POST("/login", adminController.Login)

		// Protected routes (middleware applied)
		admin.Use(middleware.AdminAuthMiddleware())
		admin.GET("/dashboard", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "Welcome to the admin dashboard!"})
		})
		admin.GET("/users", authController.GetAllUsers)      // Use authController for fetching users
		admin.GET("/cars", carController.GetCarsCount)       // Fetch total cars count
		admin.GET("/cars/make", carController.GetCarsByMake) // Fetch cars count by make
		admin.GET("/cars/year", carController.GetCarsByYear) // Fetch cars count by year
		admin.DELETE("/users/:email", authController.DeleteUser)// Add the DELETE route for deleting a user
		admin.GET("/cars/filter", carController.FilterCars)
		admin.GET("/maintenances/filter", carMaintenanceController.FilterCarMaintenances)
		admin.DELETE(("/maintenances/:maintenanceId"), carMaintenanceController.HardDeleteCarMaintenance) // Add the DELETE route for deleting a car maintenance record
		admin.DELETE("/cars/:id", carController.DeleteCar) // Add the DELETE route for deleting a car
		
	}
}
