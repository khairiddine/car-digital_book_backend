package controllers

import (
	"car_digital_book/models"
	"car_digital_book/services"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type NotificationController struct {
	service services.NotificationService
}

func NewNotificationController(service services.NotificationService) *NotificationController {
	return &NotificationController{service: service}
}

// SendNotification godoc
// @Summary Send notifications to users
// @Description Send a notification with a title, body, and target user tokens
// @Tags Notifications
// @Accept json
// @Produce json
// @Param notification body models.Notifications true "Notification payload"
// @Success 200 {object} map[string]string "Notifications sent successfully"
// @Failure 400 {object} map[string]string "Invalid JSON format"
// @Failure 500 {object} map[string]string "Failed to send notifications"
// @Router /notifications/ [post]
func (controller *NotificationController) SendNotification(c *gin.Context) {
	fmt.Println("Received request to send notification")

	var notification models.Notifications
	if err := c.ShouldBindJSON(&notification); err != nil {
		fmt.Printf("Error parsing request body: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
		return
	}

	fmt.Printf("Notification payload: %+v\n", notification)

	err := controller.service.SendNotification(notification)
	if err != nil {
		fmt.Printf("Error sending notification: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send notifications"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notifications sent successfully"})
}


func (controller *NotificationController) SendNotificationRaw(notification models.Notifications) error {
    err := controller.service.SendNotification(notification)
    if err != nil {
        fmt.Printf("Error sending notification: %v\n", err)
        return err
    }
    return nil
}