package services

import (
	"car_digital_book/models"
	"car_digital_book/repositories"

	"go.mongodb.org/mongo-driver/bson"
)

type CarMaintenanceService struct {
	repo *repositories.CarMaintenanceRepository
}

func NewCarMaintenanceService(repo *repositories.CarMaintenanceRepository) *CarMaintenanceService {
	return &CarMaintenanceService{
		repo: repo,
	}
}

func (s *CarMaintenanceService) AddCarMaintenance(vehicleID string, maintenance models.CarMaintenance) (*models.CarMaintenance, error) {
    // Add the maintenance record to the repository
    addedMaintenance, err := s.repo.AddCarMaintenance(vehicleID, maintenance)
    if err != nil {
        return nil, err
    }
    return addedMaintenance, nil
}
func (s *CarMaintenanceService) GetAllCarMaintenancesByVehicle(vehicleID string) ([]models.CarMaintenance, error) {
	return s.repo.GetAllCarMaintenances(vehicleID)
}

func (s *CarMaintenanceService) GetCarMaintenanceByID( maintenanceID string) (*models.CarMaintenance, error) {
	return s.repo.GetCarMaintenanceByID(maintenanceID)
}

func (s *CarMaintenanceService) UpdateCarMaintenance( maintenanceID string, updates bson.M) error {
	return s.repo.UpdateCarMaintenance( maintenanceID, updates)
}

func (s *CarMaintenanceService) SoftDeleteCarMaintenance( maintenanceID string) error {
	return s.repo.SoftDeleteCarMaintenance( maintenanceID)
}

func (s *CarMaintenanceService) GetActiveCarMaintenances(vehicleID string) ([]models.CarMaintenance, error) {
    return s.repo.GetActiveCarMaintenances(vehicleID)
}
func (s *CarMaintenanceService) FilterCarMaintenances(category, item string) ([]models.CarMaintenance, error) {
    return s.repo.FilterCarMaintenances(category, item)
}
// ...existing code...

func (s *CarMaintenanceService) HardDeleteCarMaintenance(maintenanceID string) error {
    return s.repo.HardDeleteCarMaintenance(maintenanceID)
}

// ...existing code...