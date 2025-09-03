package routers

import (
    "car_digital_book/controller"
    "car_digital_book/middlewares"

    "github.com/gin-gonic/gin"
)

func SetupCarRoutes(router *gin.Engine, carController *controllers.CarController) {
    auth := router.Group("/cars", middleware.AuthMiddleware()) 
    {
        auth.GET("/", carController.GetAllCars)       
        auth.GET("/:id", carController.GetCarByID)    
        auth.POST("/", carController.CreateCar)       
        auth.PUT("/:id", carController.UpdateCar)     
       
        auth.DELETE("/:id/soft-delete", carController.SoftDeleteCar) 
        auth.GET("/active", carController.GetActiveCars) 
        auth.POST("/upload", carController.UploadImage)  
        
    }
}