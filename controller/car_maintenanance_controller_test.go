package controllers

import (
    "bytes"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
)

func TestAddCarMaintenance(t *testing.T) {
    gin.SetMode(gin.TestMode)
    router := gin.Default()
    controller := NewCarMaintenanceController(nil)
    router.POST("/vehicles/:vehicleId/maintenances", controller.AddCarMaintenance)

    body := `{"category":"Engine maintenance","item":"Oil change","date":"2024-06-01"}`
    req, _ := http.NewRequest("POST", "/vehicles/1234567890abcdef12345678/maintenances", bytes.NewBufferString(body))
    req.Header.Set("Content-Type", "application/json")
    

    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    assert.Equal(t, http.StatusUnauthorized, w.Code) 
}

func TestFilterCarMaintenances(t *testing.T) {
    gin.SetMode(gin.TestMode)
    router := gin.Default()
    controller := NewCarMaintenanceController(nil)
    router.GET("/admin/maintenances/filter", controller.FilterCarMaintenances)

    req, _ := http.NewRequest("GET", "/admin/maintenances/filter?category=Engine%20maintenance", nil)
   

    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    assert.Equal(t, http.StatusInternalServerError, w.Code) 
}