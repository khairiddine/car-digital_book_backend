package services

import (
	"car_digital_book/models"
	"car_digital_book/repositories"
)

type AppSettingsService struct {
	repo repositories.AppSettingsRepository
}

func NewAppSettingsService(repo repositories.AppSettingsRepository) *AppSettingsService {
	return &AppSettingsService{repo: repo}
}

// GetAppSettings retrieves the app settings for a specific user
func (s *AppSettingsService) GetAppSettings() (*models.APPSettings, error) {
	return s.repo.GetAppSettings()
}

// UpdateAppSettings updates the app settings for a specific user
func (s *AppSettingsService) UpdateAppSettings(updatedSettings models.APPSettings) error {
	return s.repo.UpdateAppSettings(updatedSettings)
}
func (s *AppSettingsService) CreateAppSettings(defaultSettings models.APPSettings) error {
	return s.repo.CreateAppSettings(defaultSettings)
}

func (s *AppSettingsService) InitializeAppSettings(defaultSettings models.APPSettings) error {
	return s.repo.CreateAppSettings(defaultSettings)
}
