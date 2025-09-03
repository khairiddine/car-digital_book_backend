package main

import (
	"car_digital_book/config"
	controllers "car_digital_book/controller"
	"car_digital_book/docs"
	_ "car_digital_book/docs"
	"car_digital_book/jobs"
	"car_digital_book/models"
	"car_digital_book/repositories"
	"car_digital_book/routers"
	"car_digital_book/services"
	"log"
	"strings"

	"github.com/gin-contrib/cors"

	"github.com/joho/godotenv"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"context"
	"fmt"
	"os"
	"time"

	firebase "firebase.google.com/go"
	"firebase.google.com/go/messaging"
	"github.com/gin-gonic/gin"
	"google.golang.org/api/option"
)

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
// @BasePath /

// @securityDefinitions.apikey AdminBearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and admin JWT token.

func initializeFirebaseConnection(fcmClient *messaging.Client) {
	ctx := context.Background()

	msg := &messaging.Message{
		Notification: &messaging.Notification{
			Title: "Connection Test",
			Body:  "Initializing Firebase connection",
		},
		Token: "dummy_token",
	}

	_, err := fcmClient.Send(ctx, msg)
	if err != nil {
		fmt.Printf("Firebase connection initialized (expected failure): %v\n", err)
	} else {
		fmt.Println("Firebase connection initialized successfully")
	}
}

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file")
	}
}
func getAllowedOrigins() []string {
	origins := os.Getenv("CORS_ALLOW_ORIGINS")
	if origins == "" {
		return []string{"http://localhost:5173"} // default
	}
	// Split by comma and trim spaces
	parts := strings.Split(origins, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func main() {
	// Initialize Firebase
	opt := option.WithCredentialsFile("car-digital-book-firebase-adminsdk-fbsvc-131f5d637a.json")
	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		panic(fmt.Sprintf("error initializing Firebase app: %v", err))
	}
	fcmClient, err := app.Messaging(context.Background())
	if err != nil {
		panic(fmt.Sprintf("error initializing FCM client: %v", err))
	}

	initializeFirebaseConnection(fcmClient)

	// Initialize Gin
	r := gin.Default()

	// Add CORS middleware
	r.Use(cors.New(cors.Config{
		AllowOrigins:     getAllowedOrigins(),
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Swagger setup
	docs.SwaggerInfo.Title = "Car Digital Book API"
	docs.SwaggerInfo.Description = "This is the API documentation for the Car Digital Book project."
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost:8081"
	docs.SwaggerInfo.BasePath = ""
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	// Initialize Notification Service
	notificationService := services.NewNotificationService(fcmClient)
	notificationController := controllers.NewNotificationController(notificationService)
	routers.SetupNotificationRoutes(r, notificationController)

	// Initialize Database
	config.InitDB()

	// User Routes
	userRepo := repositories.NewUserRepository(config.DB.Database(config.DatabaseName))
	authService := services.NewAuthService(userRepo)
	authController := controllers.NewAuthController(authService, config.DB)
	routers.SetupAuthRoutes(r, authController)
	r.Static("/uploads", "./uploads")
	// Car Routes
	carRepo := repositories.NewCarRepository(config.DB.Database(config.DatabaseName))
	carService := services.NewCarService(carRepo)
	carController := controllers.NewCarController(carService)
	routers.SetupCarRoutes(r, carController)

	// Car Maintenance Routes
	carMainRepo := repositories.NewCarMaintenanceRepository(config.DB.Database(config.DatabaseName))
	carMainService := services.NewCarMaintenanceService(carMainRepo)
	carMainController := controllers.NewCarMaintenanceController(carMainService)
	routers.SetupCarMaintenanceRoutes(r, carMainController)

	// Settings Routes
	settingsCollection := config.DB.Database(config.DatabaseName).Collection("user")
	settingsService := services.NewSettingsService(settingsCollection)
	settingsController := controllers.NewSettingsController(settingsService)
	routers.SetupSettingsRoutes(r, settingsController)

	// App Settings Routes
	appSettingsCollection := config.DB.Database(config.DatabaseName).Collection("AppSettings")
	appSettingsRepo := repositories.NewAppSettingsRepository(appSettingsCollection)
	appSettingsService := services.NewAppSettingsService(appSettingsRepo)

	// Admin Routes
	adminController := controllers.NewAdminController()
	routers.SetupAdminRoutes(r, adminController, authController, carController, carMainController)

	// Initialize default app settings if they don't exist
	defaultSettings := models.APPSettings{
		PrivacyPolicy:     "Default Privacy Policy",
		TermsConditions:   "Default Terms and Conditions",
		MinimumAppVersion: "1.0.0",
		CurrentAppVersion: "1.0.0",
	}
	err = appSettingsService.InitializeAppSettings(defaultSettings)
	if err != nil {
		log.Fatalf("Failed to initialize app settings: %v", err)
	}

	appSettingsController := controllers.NewAppSettingsController(appSettingsService)
	routers.SetupAppSettingsRoutes(r, appSettingsController)

	// Print all routes
	for _, route := range r.Routes() {
		fmt.Printf("Method: %s, Path: %s\n", route.Method, route.Path)
	}
	host := os.Getenv("SERVER_HOST")
	port := os.Getenv("SERVER_PORT")
	// ...avant r.Run(host + ":" + port)
	jobs.StartNotificationCron(carRepo, authController, notificationController)
	pdfController := controllers.NewPDFController(carService, carMainService)
	routers.SetupPDFRoutes(r, pdfController)
	// Valeurs par défaut si manquantes
	if host == "" {
		host = "0.0.0.0"
	}
	if port == "" {
		port = "8081"
	}
	r.Run(host + ":" + port)
	fmt.Println("Server is running on 0.0.0.0:8081")
}
