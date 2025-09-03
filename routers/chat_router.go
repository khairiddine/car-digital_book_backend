package routers
import (
	"car_digital_book/controller"
	"github.com/gin-gonic/gin"
)
func ChatRoutes(router *gin.Engine, chatController *controllers.ChatController) {
    chatGroup := router.Group("/chat")
    {
        chatGroup.POST("/ask", chatController.ChatHandler)
        chatGroup.GET("/history/:user_id", chatController.ChatHistoryHandler)
    }
}