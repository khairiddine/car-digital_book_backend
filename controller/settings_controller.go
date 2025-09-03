package controllers

import (
	"car_digital_book/models"
	"car_digital_book/services"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SettingsController struct {
	settingsService *services.SettingsService
}

func NewSettingsController(settingsService *services.SettingsService) *SettingsController {
	return &SettingsController{
		settingsService: settingsService,
	}
}

// @Summary Get user settings
// @Description Retrieve settings for the authenticated user
// @Tags Settings
// @Accept json
// @Produce json
// @Success 200 {object} models.UserSettings
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Failed to fetch settings"
// @Router /settings [get]
// @Security BearerAuth
func (controller *SettingsController) GetSettings(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	settings, err := controller.settingsService.GetSettings(userID.(primitive.ObjectID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch settings"})
		return
	}

	c.JSON(http.StatusOK, settings)
}

// @Summary Update user settings
// @Description Update settings for the authenticated user
// @Tags Settings
// @Accept json
// @Produce json
// @Param settings body models.UserSettings true "Updated user settings"
// @Success 200 {object} map[string]string "Settings updated successfully"
// @Failure 400 {object} map[string]string "Invalid JSON format"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Failed to update settings"
// @Router /settings [put]
// @Security BearerAuth
func (controller *SettingsController) UpdateSettings(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	var settings models.UserSettings
	if err := c.ShouldBindJSON(&settings); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
		return
	}

	if settings.Language == "" {
		settings.Language = "en"
	}

	err := controller.settingsService.UpdateSettings(userID.(primitive.ObjectID), settings)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update settings"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Settings updated successfully"})
}

// @Summary Get notification status
// @Description Check whether notifications are enabled for the authenticated user
// @Tags Settings
// @Accept json
// @Produce json
// @Success 200 {object} map[string]bool "notifications_enabled"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Failed to fetch notification status"
// @Router /settings/notifications [get]
// @Security BearerAuth
func (controller *SettingsController) GetNotificationStatus(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	status, err := controller.settingsService.GetNotificationStatus(userID.(primitive.ObjectID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch notification status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"notifications_enabled": status})
}

// @Summary Update notification status
// @Description Enable or disable notifications for the authenticated user
// @Tags Settings
// @Accept json
// @Produce json
// @Param request body models.UserSettings true "Notification status"
// @Success 200 {object} map[string]string "Notification status updated successfully"
// @Failure 400 {object} map[string]string "Invalid JSON format"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Failed to update notification status"
// @Router /settings/notifications [put]
// @Security BearerAuth
func (controller *SettingsController) UpdateNotificationStatus(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	var request struct {
		NotificationsEnabled bool `json:"notifications_enabled"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
		return
	}

	err := controller.settingsService.UpdateNotificationStatus(userID.(primitive.ObjectID), request.NotificationsEnabled)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update notification status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification status updated successfully"})
}
