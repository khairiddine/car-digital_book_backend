package controllers

import (
	"car_digital_book/models"
	"car_digital_book/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CarMaintenanceController struct {
	service *services.CarMaintenanceService
}

func NewCarMaintenanceController(service *services.CarMaintenanceService) *CarMaintenanceController {
	return &CarMaintenanceController{service: service}
}

// @Summary Add a new car maintenance record
// @Description Add a new car maintenance record for a specific vehicle
// @Tags Car Maintenance
// @Accept json
// @Produce json
// @Param vehicleId path string true "Vehicle ID"
// @Param maintenance body models.CarMaintenance true "Car Maintenance details"
// @Success 200 {object} models.CarMaintenance "Created car maintenance details"
// @Failure 400 {object} map[string]interface{} "Invalid input"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /vehicles/{vehicleId}/maintenances [post]
// @Security BearerAuth
func (ctrl *CarMaintenanceController) AddCarMaintenance(c *gin.Context) {
	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token "})
		return
	}
	vehicleID := c.Param("vehicleId")

	// Bind the request body to a single CarMaintenance object
	var maintenance models.CarMaintenance
	if err := c.ShouldBindJSON(&maintenance); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
		return
	}

	// Call the service to add the maintenance record
	addedmainteance, err := ctrl.service.AddCarMaintenance(vehicleID, maintenance)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, addedmainteance)
}

// @Summary Update a car maintenance record
// @Description Update a specific maintenance record for a vehicle
// @Tags Car Maintenance
// @Accept json
// @Produce json
// @Param maintenanceId path string true "Maintenance ID"
// @Param maintenance body object true "Updated fields"
// @Success 200 {object} map[string]string "Car maintenance updated successfully"
// @Failure 400 {object} map[string]string "Invalid input"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /maintenances/{maintenanceId} [put]
// @Security BearerAuth
func (ctrl *CarMaintenanceController) UpdateCarMaintenance(c *gin.Context) {
	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	maintenanceID := c.Param("maintenanceId")

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
		return
	}

	err := ctrl.service.UpdateCarMaintenance(maintenanceID, updates)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Car maintenance updated successfully"})
}

// @Summary Get all car maintenances for a vehicle
// @Description Retrieve all maintenance records for a specific vehicle
// @Tags Car Maintenance
// @Produce json
// @Param vehicleId path string true "Vehicle ID"
// @Success 200 {array} models.CarMaintenance "List of car maintenance records"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /vehicles/{vehicleId}/maintenances [get]
// @Security BearerAuth
func (ctrl *CarMaintenanceController) GetAllCarMaintenancesByVehicle(c *gin.Context) {
	vehicleID := c.Param("vehicleId")
	maintenances, err := ctrl.service.GetAllCarMaintenancesByVehicle(vehicleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, maintenances)
}

// @Summary Get a car maintenance record by ID
// @Description Retrieve a specific maintenance record by ID
// @Tags Car Maintenance
// @Produce json
// @Param maintenanceId path string true "Maintenance ID"
// @Success 200 {object} models.CarMaintenance "Car maintenance record"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /maintenances/{maintenanceId} [get]
// @Security BearerAuth
func (ctrl *CarMaintenanceController) GetCarMaintenanceByID(c *gin.Context) {
	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	maintenanceID := c.Param("maintenanceId")

	maintenance, err := ctrl.service.GetCarMaintenanceByID(maintenanceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, maintenance)
}

// ...existing code...

// @Summary Hard delete a car maintenance record (Admin only)
// @Description Permanently delete a maintenance record by ID (admin only)
// @Tags Admin
// @Param maintenanceId path string true "Maintenance ID"
// @Success 200 {object} map[string]string "Car maintenance hard deleted successfully"
// @Failure 404 {object} map[string]string "Not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /admin/maintenances/{maintenanceId} [delete]
// @Security AdminBearerAuth
func (ctrl *CarMaintenanceController) HardDeleteCarMaintenance(c *gin.Context) {
	maintenanceID := c.Param("maintenanceId")
	err := ctrl.service.HardDeleteCarMaintenance(maintenanceID)
	if err != nil {
		if err.Error() == "maintenance record not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Maintenance record not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Car maintenance hard deleted successfully"})
}

// @Summary Soft delete a car maintenance record
// @Description Soft delete a maintenance record by ID
// @Tags Car Maintenance
// @Param maintenanceId path string true "Maintenance ID"
// @Success 200 {object} map[string]string "Car maintenance deleted successfully"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /maintenances/{maintenanceId} [delete]
// @Security BearerAuth
func (ctrl *CarMaintenanceController) SoftDeleteCarMaintenance(c *gin.Context) {
	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	maintenanceID := c.Param("maintenanceId")

	err := ctrl.service.SoftDeleteCarMaintenance(maintenanceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Car maintenance deleted successfully"})
}

// @Summary Get car maintenances where deleted is false
// @Description Retrieve all maintenance records for a specific vehicle where IsDeleted is false
// @Tags Car Maintenance
// @Produce json
// @Param vehicleId path string true "Vehicle ID"
// @Success 200 {array} models.CarMaintenance "List of car maintenance records where IsDeleted is false"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /vehicles/{vehicleId}/maintenances/active [get]
// @Security BearerAuth
func (ctrl *CarMaintenanceController) GetActiveCarMaintenances(c *gin.Context) {
	_, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}
	vehicleID := c.Param("vehicleId")
	maintenances, err := ctrl.service.GetActiveCarMaintenances(vehicleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, maintenances)
}

// @Summary Filter car maintenances
// @Description Filter car maintenances by category or item
// @Tags Admin
// @Produce json
// @Param category query string false "Maintenance category"
// @Param item query string false "Maintenance item"
// @Success 200 {array} models.CarMaintenance "Filtered car maintenances"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /admin/maintenances/filter [get]
// @Security AdminBearerAuth
func (ctrl *CarMaintenanceController) FilterCarMaintenances(c *gin.Context) {
	category := c.Query("category")
	item := c.Query("item")

	maintenances, err := ctrl.service.FilterCarMaintenances(category, item)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to filter maintenances"})
		return
	}
	c.JSON(http.StatusOK, maintenances)
}
