package repositories

import (
	"car_digital_book/models"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AppSettingsRepository interface {
	GetAppSettings() (*models.APPSettings, error)
	UpdateAppSettings(updatedSettings models.APPSettings) error
	CreateAppSettings(defaultSettings models.APPSettings) error
}

type AppSettingsRepositoryImpl struct {
	collection *mongo.Collection
}

// NewAppSettingsRepository initializes the AppSettings repository
func NewAppSettingsRepository(collection *mongo.Collection) AppSettingsRepository {
	return &AppSettingsRepositoryImpl{collection: collection}
}

// GetAppSettings retrieves the global app settings
func (repo *AppSettingsRepositoryImpl) GetAppSettings() (*models.APPSettings, error) {
	var appSettings models.APPSettings
	filter := bson.M{} // Empty filter to fetch the single global document

	err := repo.collection.FindOne(context.TODO(), filter).Decode(&appSettings)
	if err != nil {
		return nil, err
	}

	return &appSettings, nil
}

// UpdateAppSettings updates the global app settings
func (repo *AppSettingsRepositoryImpl) UpdateAppSettings(updatedSettings models.APPSettings) error {
	filter := bson.M{} // Empty filter to update the single global document
	update := bson.M{
		"$set": bson.M{
			"privacy_policy":      updatedSettings.PrivacyPolicy,
			"terms_conditions":    updatedSettings.TermsConditions,
			"app_version":         updatedSettings.AppVersion,
			"minimum_app_version": updatedSettings.MinimumAppVersion,
			"current_app_version": updatedSettings.CurrentAppVersion,
		},
	}

	_, err := repo.collection.UpdateOne(context.TODO(), filter, update)
	return err
}

// CreateAppSettings creates the app settings document if it doesn't already exist
func (repo *AppSettingsRepositoryImpl) CreateAppSettings(defaultSettings models.APPSettings) error {
	// Check if the document already exists
	filter := bson.M{}
	count, err := repo.collection.CountDocuments(context.TODO(), filter)
	if err != nil {
		return err
	}

	// If no document exists, insert the default settings
	if count == 0 {
		_, err := repo.collection.InsertOne(context.TODO(), defaultSettings)
		return err
	}

	return nil // Document already exists, no need to create
}
