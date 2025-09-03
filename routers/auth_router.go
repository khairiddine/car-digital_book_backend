package routers

import (
	controllers "car_digital_book/controller"
	middleware "car_digital_book/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupAuthRoutes(router *gin.Engine, authController *controllers.AuthController) {
	router.POST("/social-login", authController.SocialLogin)

	protected := router.Group("/user")
	protected.Use(middleware.AuthMiddleware())
	protected.GET("/profile", authController.GetUserProfile)
	
	protected.PUT("/update/profile", authController.UpdateUserProfile)

}
