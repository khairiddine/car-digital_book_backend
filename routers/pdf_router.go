package routers

import (
    "car_digital_book/controller"
    "car_digital_book/middlewares"

    "github.com/gin-gonic/gin"
)

func SetupPDFRoutes(router *gin.Engine, pdfController *controllers.PDFController) {
    auth := router.Group("/pdf", middleware.AuthMiddleware())
    {
        auth.GET("/:id", pdfController.GeneratePDF) 
    }
}