package services

import (
	"car_digital_book/models"
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type SettingsService struct {
	userCollection *mongo.Collection
}

func NewSettingsService(userCollection *mongo.Collection) *SettingsService {
	return &SettingsService{
		userCollection: userCollection,
	}
}

// GetSettings retrieves the settings for a specific user
func (s *SettingsService) GetSettings(userID primitive.ObjectID) (models.UserSettings, error) {
	var user struct {
		Settings models.UserSettings `bson:"settings"`
	}
	filter := bson.M{"_id": userID}

	fmt.Printf("Querying database with filter: %+v\n", filter)

	err := s.userCollection.FindOne(context.Background(), filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			fmt.Printf("No document found for userID: %s\n", userID.Hex())
			return models.UserSettings{}, fmt.Errorf("user settings not found")
		}
		fmt.Printf("Error fetching settings for userID %s: %v\n", userID.Hex(), err)
		return models.UserSettings{}, fmt.Errorf("failed to fetch settings: %v", err)
	}

	fmt.Printf("Fetched settings: %+v\n", user.Settings)
	return user.Settings, nil
}

// UpdateSettings updates the settings for a specific user
func (s *SettingsService) UpdateSettings(userID primitive.ObjectID, settings models.UserSettings) error {
	filter := bson.M{"_id": userID}
	update := bson.M{
		"$set": bson.M{
			"settings": settings,
		},
	}

	_, err := s.userCollection.UpdateOne(context.Background(), filter, update)
	return err
}

// GetNotificationStatus retrieves the notification status for a specific user
func (s *SettingsService) GetNotificationStatus(userID primitive.ObjectID) (bool, error) {
	var user struct {
		Settings struct {
			NotificationsEnabled bool `bson:"notifications_enabled"`
		} `bson:"settings"`
	}
	filter := bson.M{"_id": userID}

	err := s.userCollection.FindOne(context.Background(), filter).Decode(&user)
	if err != nil {
		return false, err
	}

	return user.Settings.NotificationsEnabled, nil
}

// UpdateNotificationStatus updates the notification status for a specific user
func (s *SettingsService) UpdateNotificationStatus(userID primitive.ObjectID, notificationsEnabled bool) error {
	filter := bson.M{"_id": userID}
	update := bson.M{
		"$set": bson.M{
			"settings.notifications_enabled": notificationsEnabled,
		},
	}

	_, err := s.userCollection.UpdateOne(context.Background(), filter, update)
	return err
}
