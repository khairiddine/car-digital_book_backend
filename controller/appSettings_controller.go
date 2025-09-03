package controllers

import (
	"car_digital_book/models"
	"car_digital_book/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AppSettingsController struct {
	service *services.AppSettingsService
}

func NewAppSettingsController(service *services.AppSettingsService) *AppSettingsController {
	return &AppSettingsController{service: service}
}

// @Summary Get application settings
// @Description Retrieve app settings like privacy policy, terms, and app version info for the authenticated user
// @Tags AppSettings
// @Accept json
// @Produce json
// @Success 200 {object} models.APPSettings
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Failed to fetch app settings"
// @Router /app-settings [get]
// @Security BearerAuth
func (controller *AppSettingsController) GetAppSettings(c *gin.Context) {
	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}
	appSettings, err := controller.service.GetAppSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch app settings"})
		return
	}

	c.JSON(http.StatusOK, appSettings)
}

// @Summary Update application settings
// @Description Update settings such as privacy policy, terms, or app version info for the authenticated user
// @Tags AppSettings
// @Accept json
// @Produce json
// @Param settings body models.APPSettings true "Updated application settings"
// @Success 200 {object} map[string]string "App settings updated successfully"
// @Failure 400 {object} map[string]string "Invalid JSON format"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Failed to update app settings"
// @Router /app-settings [put]
// @Security AdminBearerAuth
func (controller *AppSettingsController) UpdateAppSettings(c *gin.Context) {
	var updatedSettings models.APPSettings
	if err := c.ShouldBindJSON(&updatedSettings); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
		return
	}

	err := controller.service.UpdateAppSettings(updatedSettings)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update app settings"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "App settings updated successfully"})
}
