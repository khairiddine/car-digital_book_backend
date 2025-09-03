package controllers

import (
	"car_digital_book/models"
	"car_digital_book/services"
	"car_digital_book/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
type AuthController struct {
	AuthService *services.AuthService
	DBClient    *mongo.Client
}

type SocialLoginInput struct {
	Email       string `json:"email" binding:"required,email"`
	GoogleToken string `json:"google_token" binding:"required"`
	AccountID   string `json:"account_id" binding:"required"`
	DeviceToken string `json:"device_token" binding:"required"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
}

func NewAuthController(authService *services.AuthService, dbClient *mongo.Client) *AuthController {
	return &AuthController{AuthService: authService, DBClient: dbClient}
}

// @Summary Login with Google
// @Description Authenticate a user using their Google account and return a JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Param input body SocialLoginInput true "Social Login Input"
// @Success 200 {object} map[string]interface{} "Token and user information"
// @Failure 400 {object} map[string]interface{} "Invalid input"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /social-login [post]
func (c *AuthController) SocialLogin(ctx *gin.Context) {
	var input SocialLoginInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	googleEmail, googleAccountID, err := VerifyGoogleToken(input.GoogleToken)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": fmt.Sprintf("Invalid Google token: %v", err)})
		return
	}

	if googleEmail != input.Email || googleAccountID != input.AccountID {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Email or Account ID mismatch"})
		return
	}

	collection := c.DBClient.Database("khairiddineboukadida").Collection("user")

	var user models.User
	err = collection.FindOne(context.TODO(), bson.M{"email": input.Email}).Decode(&user)

	if err == mongo.ErrNoDocuments {
		// Create a new user if not found
		newUser := models.User{
			ID:          primitive.NewObjectID(),
			Email:       input.Email,
			FirstName:   "",
			LastName:    "",
			CreatedAt:   time.Now(),
			DeviceToken: input.DeviceToken, // Save device_token
			Settings: models.UserSettings{
				NotificationsEnabled: true, // Default value
				Language:             "en",
			}}

		_, err := collection.InsertOne(context.TODO(), newUser)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

		user = newUser
	} else if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Database error: %v", err)})
		return
	} else {
		// Update the device_token for existing user
		update := bson.M{"$set": bson.M{"device_token": input.DeviceToken}}
		_, err := collection.UpdateOne(context.TODO(), bson.M{"email": input.Email}, update)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update device token"})
			return
		}
		user.DeviceToken = input.DeviceToken
	}

	// Generate JWT token
	token, err := utils.GenerateJWT(user.Email, user.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate token: %v", err)})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"token": token, "user": user})
}

// GetUserProfile godoc
// @Summary Get user profile
// @Description Retrieve the profile information of the authenticated user
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "User profile information"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "User not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /user/profile [get]
func (c *AuthController) GetUserProfile(ctx *gin.Context) {

	email, exists := ctx.Get("email")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "User email not found in context"})
		return
	}

	userEmail := email.(string)

	collection := c.DBClient.Database("khairiddineboukadida").Collection("user")
	var user models.User
	err := collection.FindOne(context.TODO(), bson.M{"email": userEmail}).Decode(&user)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		}
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"id":           user.ID.Hex(),
		"email":        user.Email,
		"created_at":   user.CreatedAt,
		"first_name":   user.FirstName,
		"last_name":    user.LastName,
		"userSettings": user.Settings,
		"device_token": user.DeviceToken,
	})
}
func VerifyGoogleToken(idToken string) (string, string, error) {
	const googleCertsURL = "https://www.googleapis.com/oauth2/v3/certs"

	// Fetch Google public keys
	fmt.Println("Fetching Google public keys...")
	resp, err := http.Get(googleCertsURL)
	if err != nil {
		fmt.Printf("Error fetching Google public keys: %v\n", err)
		return "", "", errors.New("failed to fetch Google public keys")
	}
	defer resp.Body.Close()

	var certs map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&certs); err != nil {
		fmt.Printf("Error decoding Google public keys: %v\n", err)
		return "", "", errors.New("failed to decode Google public keys")
	}

	// Parse the token
	fmt.Println("Parsing Google token...")
	token, err := jwt.Parse(idToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			fmt.Println("Unexpected signing method")
			return nil, errors.New("unexpected signing method")
		}

		kid, ok := token.Header["kid"].(string)
		if !ok {
			fmt.Println("Missing kid in token header")
			return nil, errors.New("missing kid in token header")
		}

		keys, ok := certs["keys"].([]interface{})
		if !ok {
			fmt.Println("No keys found in Google response")
			return nil, errors.New("no keys found in Google response")
		}

		for _, key := range keys {
			k := key.(map[string]interface{})
			if k["kid"] == kid {
				n := k["n"].(string)
				e := k["e"].(string)
				pubKey, err := utils.ParseRSAPublicKey(n, e)
				if err != nil {
					fmt.Printf("Error parsing RSA public key: %v\n", err)
					return nil, err
				}
				return pubKey, nil
			}
		}
		fmt.Println("Matching key not found")
		return nil, errors.New("matching key not found")
	})

	if err != nil || !token.Valid {
		fmt.Printf("Invalid Google token: %v\n", err)
		return "", "", errors.New("invalid Google token")
	}

	// Extract claims
	fmt.Println("Extracting claims from token...")
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		fmt.Println("Invalid token claims")
		return "", "", errors.New("invalid token claims")
	}

	email, ok := claims["email"].(string)
	if !ok {
		fmt.Println("Email not found in token")
		return "", "", errors.New("email not found in token")
	}

	sub, ok := claims["sub"].(string)
	if !ok {
		fmt.Println("Account ID not found in token")
		return "", "", errors.New("account ID not found in token")
	}

	fmt.Printf("Google token verified successfully: email=%s, sub=%s", email, sub)
	return email, sub, nil
}

// GetAllUsers godoc
// @Summary Get all users
// @Description Retrieve all users and their data along with the total user count
// @Tags Admin
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "List of users and user count"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /admin/users [get]
func (c *AuthController) GetAllUsers(ctx *gin.Context) {
	collection := c.DBClient.Database("khairiddineboukadida").Collection("user")

	// Fetch all users
	cursor, err := collection.Find(context.TODO(), bson.M{})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
		return
	}
	defer cursor.Close(context.TODO())

	var users []models.User
	for cursor.Next(context.TODO()) {
		var user models.User
		if err := cursor.Decode(&user); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode user data"})
			return
		}
		users = append(users, user)
	}

	// Count total users
	userCount, err := collection.CountDocuments(context.TODO(), bson.M{})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count users"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"users":      users,
		"user_count": userCount,
	})
}
// @Summary Update user profile
// @Description Update the firstname and lastname of the authenticated user
// @Tags User
// @Accept json
// @Produce json
// @Param profile body map[string]string true "User profile update"
// @Success 200 {object} map[string]string "Profile updated successfully"
// @Failure 400 {object} map[string]string "Invalid input"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Failed to update profile"
// @Router /user/update/profile [put]
// @Security BearerAuth
func (c *AuthController) UpdateUserProfile(ctx *gin.Context) {
    email, exists := ctx.Get("email")
    if !exists {
        ctx.JSON(http.StatusUnauthorized, gin.H{"error": "User email not found in context"})
        return
    }

    var input struct {
        FirstName string `json:"first_name" binding:"required"`
        LastName  string `json:"last_name" binding:"required"`
    }

    if err := ctx.ShouldBindJSON(&input); err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
        return
    }

    collection := c.DBClient.Database("khairiddineboukadida").Collection("user")
    filter := bson.M{"email": email.(string)}
    update := bson.M{"$set": bson.M{"first_name": input.FirstName, "last_name": input.LastName}}

    _, err := collection.UpdateOne(context.TODO(), filter, update)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
        return
    }

    ctx.JSON(http.StatusOK, gin.H{"message": "Profile updated successfully"})
}

// @Summary Delete a user
// @Description Allow an admin to delete a user by their email
// @Tags Admin
// @Produce json
// @Param email path string true "User email to delete"
// @Success 200 {object} map[string]string "User deleted successfully"
// @Failure 400 {object} map[string]string "Invalid email"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "User not found"
// @Failure 500 {object} map[string]string "Failed to delete user"
// @Router /admin/users/{email} [delete]
// @Security AdminBearerAuth
func (c *AuthController) DeleteUser(ctx *gin.Context) {
    email := ctx.Param("email")
    if email == "" {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid email"})
        return
    }

    collection := c.DBClient.Database("khairiddineboukadida").Collection("user")
    filter := bson.M{"email": email}

    result, err := collection.DeleteOne(context.TODO(), filter)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete user"})
        return
    }

    if result.DeletedCount == 0 {
        ctx.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        return
    }

    ctx.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}

func (c *AuthController) GetAllUsersRaw() ([]models.User, error) {
    collection := c.DBClient.Database("khairiddineboukadida").Collection("user")
    cursor, err := collection.Find(context.TODO(), bson.M{})
    if err != nil {
        return nil, err
    }
    defer cursor.Close(context.TODO())

    var users []models.User
    for cursor.Next(context.TODO()) {
        var user models.User
        if err := cursor.Decode(&user); err != nil {
            return nil, err
        }
        users = append(users, user)
    }
    return users, nil
}