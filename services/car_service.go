package services

import (
	"car_digital_book/models"
	"car_digital_book/repositories"

	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CarService struct {
	repo *repositories.CarRepository
}

func NewCarService(repo *repositories.CarRepository) *CarService {
	return &CarService{
		repo: repo,
	}
}

func (s *CarService) CreateCar(userID primitive.ObjectID, car *models.Car) (*models.Car, error) {
	// Set the userID in the car model
	car.UserID = userID
	return s.repo.CreateCar(car)
}

func (s *CarService) GetCarByID(carID string, userID primitive.ObjectID) (*models.Car, error) {
	car, err := s.repo.GetCarByID(carID)
	if err != nil {
		return nil, err
	}

	// Validate ownership
	if car.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to car")
	}

	return car, nil
}

func (s *CarService) GetAllCarsByUserID(userID primitive.ObjectID) ([]models.Car, error) {
	cars, err := s.repo.GetAllCarsByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve cars for user: %v", err)
	}
	return cars, nil
}
func (s *CarService) UpdateCar(carID string, userID primitive.ObjectID, updateFields map[string]interface{}) (*models.Car, error) {
	car, err := s.repo.GetCarByID(carID)
	if err != nil {
		return nil, err
	}

	// Validate ownership
	if car.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to car")
	}

	return s.repo.UpdateCar(carID, updateFields)
}
// ...existing code...

// Admin can delete any car by ID
func (s *CarService) AdminDeleteCar(carID string) error {
    return s.repo.DeleteCar(carID)
}

// ...existing code...

func (s *CarService) SoftDeleteCar(carID string, userID primitive.ObjectID) error {
	car, err := s.repo.GetCarByID(carID)
	if err != nil {
		return err
	}

	// Validate ownership
	if car.UserID != userID {
		return fmt.Errorf("unauthorized access to car")
	}

	return s.repo.SoftDeleteCar(carID, userID)
}

func (s *CarService) GetActiveCars(userID primitive.ObjectID) ([]models.Car, error) {
	cars, err := s.repo.GetActiveCars(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve active cars for user: %v", err)
	}
	return cars, nil
}

// New Service: Get total cars count
func (s *CarService) GetCarsCount() (int64, error) {
    count, err := s.repo.CountCars()
    if err != nil {
        return 0, fmt.Errorf("failed to count cars: %v", err)
    }
    return count, nil
}

// New Service: Get cars count by make
func (s *CarService) GetCarsByMake() ([]bson.M, error) {
    results, err := s.repo.GroupCarsByMake()
    if err != nil {
        return nil, fmt.Errorf("failed to fetch cars by make: %v", err)
    }
    return results, nil
}

// New Service: Get cars count by year
func (s *CarService) GetCarsByYear() ([]bson.M, error) {
    results, err := s.repo.GroupCarsByYear()
    if err != nil {
        return nil, fmt.Errorf("failed to fetch cars by year: %v", err)
    }
    return results, nil
}

func (s *CarService) FilterCars(make, model, year string) ([]models.Car, error) {
    return s.repo.FilterCars(make, model, year)
}