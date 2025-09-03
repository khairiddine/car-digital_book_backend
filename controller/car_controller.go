package controllers

import (
	"car_digital_book/models"
	"car_digital_book/services"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CarController struct {
	service *services.CarService
}

func NewCarController(service *services.CarService) *CarController {
	return &CarController{
		service: service,
	}
}

// @Summary Create a new car
// @Description Add a new car for a specific user
// @Tags Cars
// @Accept json
// @Produce json
// @Param car body models.Car true "Car details"
// @Success 200 {object} models.Car "Created car details"
// @Failure 400 {object} map[string]interface{} "Invalid input"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /cars [post]
// @Security BearerAuth
func (car *CarController) CreateCar(c *gin.Context) {
	// Extract userID from the JWT token claims
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	var newCar models.Car
	if err := c.ShouldBindJSON(&newCar); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
		return
	}

	// Pass the userID to the service layer
	createdCar, err := car.service.CreateCar(userID.(primitive.ObjectID), &newCar)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, createdCar)
}

// @Summary Get car by ID
// @Description Retrieve details of a specific car by its ID
// @Tags Cars
// @Produce json
// @Param id path string true "Car ID"
// @Success 200 {object} models.Car "Car details"
// @Failure 400 {object} map[string]interface{} "Invalid input"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /cars/{id} [get]
// @Security BearerAuth
func (car *CarController) GetCarByID(c *gin.Context) {
	// Extract userID from the JWT token claims
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	carID := c.Param("id")
	if carID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Car ID is required"})
		return
	}

	carDetails, err := car.service.GetCarByID(carID, userID.(primitive.ObjectID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, carDetails)
}

// @Summary Update car details
// @Description Update details of a specific car by its ID
// @Tags Cars
// @Accept json
// @Produce json
// @Param id path string true "Car ID"
// @Param car body map[string]interface{} true "Updated car details"
// @Success 200 {object} models.Car "Updated car details"
// @Failure 400 {object} map[string]interface{} "Invalid input"
// @Failure 404 {object} map[string]interface{} "Car not found"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Router /cars/{id} [put]
// @Security BearerAuth
func (car *CarController) UpdateCar(c *gin.Context) {
	// Extract userID from the JWT token claims
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	carID := c.Param("id")
	if carID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Car ID is required"})
		return
	}

	var updateFields map[string]interface{}
	if err := c.BindJSON(&updateFields); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedCar, err := car.service.UpdateCar(carID, userID.(primitive.ObjectID), updateFields)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updatedCar)
}

// @Summary Get all cars for a user
// @Description Retrieve all cars associated with the authenticated user
// @Tags Cars
// @Produce json
// @Success 200 {array} models.Car "List of cars"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /cars [get]
// @Security BearerAuth
func (car *CarController) GetAllCars(c *gin.Context) {
	// Extract userID from the JWT token claims
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	// Cast userID to primitive.ObjectID
	userObjID, ok := userID.(primitive.ObjectID)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse user ID"})
		return
	}

	cars, err := car.service.GetAllCarsByUserID(userObjID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, cars)
}

// @Summary Hard delete a car
// @Description Permanently delete a car by its ID (admin only)
// @Tags Admin
// @Produce json
// @Param id path string true "Car ID"
// @Success 200 {object} map[string]string "Car deleted successfully"
// @Failure 400 {object} map[string]string "Invalid input"
// @Failure 404 {object} map[string]string "Car not found"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /admin/cars/{id} [delete]
// @Security AdminBearerAuth
func (car *CarController) DeleteCar(c *gin.Context) {
	carID := c.Param("id")
	if carID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Car ID is required"})
		return
	}

	err := car.service.AdminDeleteCar(carID)
	if err != nil {
		if err.Error() == "car not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Car not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Car deleted successfully"})
}

// ...existing code...
// @Summary Soft delete a car
// @Description Mark a car as deleted without permanently removing it
// @Tags Cars
// @Produce json
// @Param id path string true "Car ID"
// @Success 200 {object} map[string]string "Car soft deleted successfully"
// @Failure 400 {object} map[string]string "Invalid input"
// @Failure 404 {object} map[string]string "Car not found"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /cars/{id}/soft-delete [delete]
// @Security BearerAuth
func (car *CarController) SoftDeleteCar(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	carID := c.Param("id")
	if carID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Car ID is required"})
		return
	}

	err := car.service.SoftDeleteCar(carID, userID.(primitive.ObjectID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Car soft deleted successfully"})
}

// @Summary Get cars where deleted is false
// @Description Retrieve all cars that are not marked as deleted for the authenticated user
// @Tags Cars
// @Produce json
// @Success 200 {array} models.Car "List of cars where deleted is false"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /cars/active [get]
// @Security BearerAuth
func (car *CarController) GetActiveCars(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in token"})
		return
	}

	userObjID, ok := userID.(primitive.ObjectID)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse user ID"})
		return
	}

	cars, err := car.service.GetActiveCars(userObjID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, cars)
}

// @Summary Get cars count by year
// @Description Retrieve the count of cars grouped by year
// @Tags Admin
// @Produce json
// @Security AdminBearerAuth
// @Success 200 {object} map[string]interface{} "Cars count by year"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /admin/cars/year [get]
func (car *CarController) GetCarsByYear(c *gin.Context) {
	carsByYear, err := car.service.GetCarsByYear()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch cars by year"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": carsByYear,
	})
}

// @Summary Get cars count by make
// @Description Retrieve the count of cars grouped by make
// @Tags Admin
// @Produce json
// @Security AdminBearerAuth
// @Success 200 {object} map[string]interface{} "Cars count by make"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /admin/cars/make [get]
func (car *CarController) GetCarsByMake(c *gin.Context) {
	carsByMake, err := car.service.GetCarsByMake()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch cars by make"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": carsByMake,
	})
}

// @Summary Get total cars count
// @Description Retrieve the total count of cars in the database
// @Tags Admin
// @Produce json
// @Security AdminBearerAuth
// @Success 200 {object} map[string]interface{} "Total cars count"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /admin/cars [get]
func (car *CarController) GetCarsCount(c *gin.Context) {
	carCount, err := car.service.GetCarsCount()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count cars"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"car_count": carCount,
	})
}

// @Summary Upload an image
// @Description Upload an image to the server and return its URL
// @Tags Cars
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Image file to upload"
// @Success 200 {object} map[string]string "Uploaded image URL"
// @Failure 400 {object} map[string]string "Failed to read file"
// @Failure 500 {object} map[string]string "Failed to save file"
// @Router /cars/upload [post]
// @Security BearerAuth
func (car *CarController) UploadImage(c *gin.Context) {
	// Retrieve the file from the request
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read file"})
		return
	}
	defer file.Close()

	// Generate a unique filename
	uniqueFileName := uuid.New().String() + filepath.Ext(header.Filename)

	// Define the storage path (e.g., local storage)
	storagePath := "./uploads/" + uniqueFileName

	// Create the uploads directory if it doesn't exist
	if err := os.MkdirAll("./uploads", os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create uploads directory"})
		return
	}

	// Save the file to the storage path
	out, err := os.Create(storagePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}
	defer out.Close()

	// Copy the file content to the destination
	_, err = io.Copy(out, file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to write file"})
		return
	}

	// Return the file URL
	fileURL := fmt.Sprintf("http://%s/uploads/%s", c.Request.Host, uniqueFileName)
	c.JSON(http.StatusOK, gin.H{"url": fileURL})
}

// @Summary Admin filter cars
// @Description Filter cars by make, model, year (admin only)
// @Tags Admin
// @Produce json
// @Param make query string false "Car make"
// @Param model query string false "Car model"
// @Param year query string false "Car year"
// @Success 200 {array} models.Car "Filtered cars"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /admin/cars/filter [get]
// @Security AdminBearerAuth
func (car *CarController) FilterCars(c *gin.Context) {
	make := c.Query("make")
	model := c.Query("model")
	year := c.Query("year")

	cars, err := car.service.FilterCars(make, model, year)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to filter cars"})
		return
	}
	c.JSON(http.StatusOK, cars)
}
