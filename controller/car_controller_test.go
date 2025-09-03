package controllers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCreateCar(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.Default()

	controller := NewCarController(nil)
	router.POST("/cars", controller.CreateCar)

	body := `{"make":"Toyota","model":"Yaris","year":2020}`
	req, _ := http.NewRequest("POST", "/cars", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestFilterCars(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	controller := NewCarController(nil)
	router.GET("/admin/cars/filter", controller.FilterCars)

	req, _ := http.NewRequest("GET", "/admin/cars/filter?make=toyota&year=2020", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
