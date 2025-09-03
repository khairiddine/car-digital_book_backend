package controllers

import (
	"net/http"
	
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
)

type AdminController struct{}

func NewAdminController() *AdminController {
	return &AdminController{}
}
var secretKey string


// @Summary Admin Login
// @Description Authenticate the admin user
// @Tags Admin
// @Accept json
// @Produce json
// @Param credentials body map[string]string true "Admin credentials"
// @Success 200 {object} map[string]string "JWT token"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /admin/login [post]
func (ctrl *AdminController) Login(c *gin.Context) {
    var credentials struct {
        Username string `json:"username" binding:"required"`
        Password string `json:"password" binding:"required"`
    }

    if err := c.ShouldBindJSON(&credentials); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
        return
    }

    // Hardcoded admin credentials
    if credentials.Username != "admin" || credentials.Password != "admin" {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
        return
    }

    // Generate JWT token
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "username": credentials.Username,
        "password": credentials.Password,
        "role":     "admin",
        "exp":      time.Now().Add(time.Hour * 24).Unix(),
    })

    tokenString, err := token.SignedString([]byte(secretKey)) // Use secretKey here
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"token": tokenString})
}