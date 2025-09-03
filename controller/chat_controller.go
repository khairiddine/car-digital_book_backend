package controllers

import (
    "car_digital_book/models"
    "car_digital_book/services"
    "car_digital_book/repositories"
    "net/http"

    "github.com/gin-gonic/gin"
)

type ChatController struct {
    ChatRepo *repositories.ChatMessage
}

func (ctrl *ChatController) ChatHandler(c *gin.Context) {
    var request struct {
        UserID   string `json:"user_id"`
        Question string `json:"question"`
    }


    if err := c.BindJSON(&request); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Requête invalide"})
        return
    }


    aiResponse := services.GetAIResponse(request.Question)
    chatMessage := models.ChatMessage{
        UserID:   request.UserID,
        Question: request.Question,
        Response: aiResponse,
    }
    if err := ctrl.ChatRepo.AddChatMessage(chatMessage); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur d'enregistrement du chat"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"response": aiResponse})
}

func (ctrl *ChatController) ChatHistoryHandler(c *gin.Context) {
    userID := c.Param("user_id")

    history, err := ctrl.ChatRepo.GetChatHistory(userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de récupérer l'historique"})
        return
    }

    c.JSON(http.StatusOK, history)
}