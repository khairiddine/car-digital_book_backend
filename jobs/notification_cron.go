package jobs

import (
	controllers "car_digital_book/controller"
	"car_digital_book/models"
	"car_digital_book/repositories"
	"context"
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Pass the controllers, not the repositories/services
func StartNotificationCron(
	carRepo *repositories.CarRepository,
	authController *controllers.AuthController,
	notificationController *controllers.NotificationController,
) {
	c := cron.New()
	c.AddFunc("0 8 * * *", func() {
		fmt.Println("Running notification cron job...")
		SendReminders(carRepo, authController, notificationController)
	})
	c.Start()
}

func SendReminders(
	carRepo *repositories.CarRepository,
	authController *controllers.AuthController,
	notificationController *controllers.NotificationController,
) {
	ctx := context.TODO()
	cars, err := carRepo.GetAllCars(ctx)
	if err != nil {
		fmt.Println("Error fetching cars:", err)
		return
	}

	// Get all users (from controller)
	users := getAllUsersFromController(authController)
	now := time.Now()
	for _, car := range cars {
		user := findUserByID(users, car.UserID)
		if user == nil || user.DeviceToken == "" {
			continue
		}
		// Rappel vignette
		if car.VignetteDate != "" {
			vignetteDate, _ := time.Parse("2006-01-02", car.VignetteDate)
			daysBefore := vignetteDate.Sub(now).Hours() / 24
if daysBefore <= 7 && daysBefore >= 1 {
    sendUserNotif(notificationController, user.DeviceToken, "Rappel : Votre vignette expire bientôt !")
}
		}
		// Rappel visite technique
		if car.VisiteDate != "" {
			visiteDate, _ := time.Parse("2006-01-02", car.VisiteDate)
			daysBefore := visiteDate.Sub(now).Hours() / 24
if daysBefore <= 7 && daysBefore >= 1 {
    sendUserNotif(notificationController, user.DeviceToken, "Rappel : Votre visite technique approche !")
}
		}
		// Rappel vidange
		if car.CurrentMileage >= 95000 && car.CurrentMileage < 100000 {
			sendUserNotif(notificationController, user.DeviceToken, "Rappel : Pensez à faire la vidange avant 100 000 km !")
		}
	}
}

// Helper to get all users from AuthController
func getAllUsersFromController(authController *controllers.AuthController) []models.User {
	
	users, _ := authController.GetAllUsersRaw() 
	return users
}

// Helper to find user by ObjectID
func findUserByID(users []models.User, id primitive.ObjectID) *models.User {
	for _, user := range users {
		if user.ID == id {
			return &user
		}
	}
	return nil
}

// Helper to send notification using the controller
func sendUserNotif(notificationController *controllers.NotificationController, deviceToken, message string) {
	notification := models.Notifications{
		Title:  "Asteroidea",
		Body:   message,
		Tokens: []string{deviceToken},
	}
	
	notificationController.SendNotificationRaw(notification) 
}
