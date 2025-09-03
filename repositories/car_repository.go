package repositories

import (
	"car_digital_book/models"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/agnivade/levenshtein"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type CarRepository struct {
	Collection *mongo.Collection
}

func NewCarRepository(db *mongo.Database) *CarRepository {
	return &CarRepository{
		Collection: db.Collection("cars"),
	}
}

func (r *CarRepository) CreateCar(car *models.Car) (*models.Car, error) {
	// Generate a new ObjectID for the car
	car.ID = primitive.NewObjectID()

	// Insert the car into the database
	_, err := r.Collection.InsertOne(context.TODO(), car)
	if err != nil {
		return nil, fmt.Errorf("failed to create car: %v", err)
	}

	return car, nil
}

// GetCarByID retrieves a car by its ID
func (r *CarRepository) GetCarByID(carID string) (*models.Car, error) {
	carObjID, err := primitive.ObjectIDFromHex(carID)
	if err != nil {
		return nil, fmt.Errorf("invalid car ID: %v", err)
	}

	var car models.Car
	err = r.Collection.FindOne(context.TODO(), bson.M{"_id": carObjID}).Decode(&car)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("car not found")
		}
		return nil, fmt.Errorf("failed to retrieve car: %v", err)
	}

	return &car, nil
}

func (r *CarRepository) GetAllCarsByUserID(userID primitive.ObjectID) ([]models.Car, error) {
	filter := bson.M{"user_id": userID}
	cursor, err := r.Collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve cars: %v", err)
	}
	defer cursor.Close(context.TODO())

	var cars []models.Car
	if err = cursor.All(context.TODO(), &cars); err != nil {
		return nil, fmt.Errorf("failed to decode cars: %v", err)
	}

	return cars, nil
}
func (r *CarRepository) DeleteCar(carID string) error {
    carObjID, err := primitive.ObjectIDFromHex(carID)
    if err != nil {
        return fmt.Errorf("invalid car ID: %v", err)
    }

    result, err := r.Collection.DeleteOne(context.TODO(), bson.M{"_id": carObjID})
    if err != nil {
        return fmt.Errorf("failed to delete car: %v", err)
    }
    if result.DeletedCount == 0 {
        return fmt.Errorf("car not found")
    }

    return nil
}
func (r *CarRepository) UpdateCar(carID string, updateFields map[string]interface{}) (*models.Car, error) {
    carObjID, err := primitive.ObjectIDFromHex(carID)
    if err != nil {
        return nil, fmt.Errorf("invalid car ID: %v", err)
    }

    existingCar, err := r.GetCarByID(carID)
    if err != nil {
        return nil, fmt.Errorf("failed to retrieve car: %v", err)
    }

    for key, value := range updateFields {
        switch key {
        case "make":
            if v, ok := value.(string); ok {
                existingCar.Make = v
            }
        case "model":
            if v, ok := value.(string); ok {
                existingCar.Model = v
            }
        case "year":
            if v, ok := value.(float64); ok {
                existingCar.Year = int(v)
            }
        case "type":
            if v, ok := value.(string); ok {
                existingCar.Type = v
            }
        case "color":
            if v, ok := value.(string); ok {
                existingCar.Color = v
            }
        case "condition":
            if v, ok := value.(string); ok {
                existingCar.Condition = v
            }
        case "number_of_owners":
            if v, ok := value.(float64); ok {
                existingCar.NumberOfOwners = int(v)
            }
        case "previous_usage":
            if v, ok := value.(string); ok {
                existingCar.PreviousUsage = v
            }
        case "body_type":
            if v, ok := value.(string); ok {
                existingCar.BodyType = v
            }
        case "engine_power":
            if v, ok := value.(string); ok {
                existingCar.EnginePower = v
            }
        case "engine_displacement":
            if v, ok := value.(string); ok {
                existingCar.EngineDisplacement = v
            }
        case "number_of_cylinders":
            if v, ok := value.(float64); ok {
                existingCar.NumberOfCylinders = int(v)
            }
        case "current_mileage":
            if v, ok := value.(float64); ok {
                existingCar.CurrentMileage = v
            }
      
        case "fuel_type":
            if v, ok := value.(string); ok {
                existingCar.FuelType = v
            }
        case "estimated_range":
            if v, ok := value.(string); ok {
                existingCar.EstimatedRange = v
            }
        case "registration_plate":
            if v, ok := value.(string); ok {
                existingCar.RegistrationPlate = v
            }
        case "inspection_validity":
            if v, ok := value.(string); ok {
                existingCar.InspectionValidity = v
            }
        case "insurance_expiry":
            if v, ok := value.(string); ok {
                existingCar.InsuranceExpiry = v
            }
        case "vin":
            if v, ok := value.(string); ok {
                existingCar.VIN = v
            }
        case "accident_status":
            if v, ok := value.(bool); ok {
                existingCar.AccidentStatus = v
            }
        case "gearbox_type":
            if v, ok := value.(string); ok {
                existingCar.GearboxType = v
            }
        case "vignette_date":
            if v, ok := value.(string); ok {  
                existingCar.VignetteDate = v
            }
        case "visite_date":
            if v, ok := value.(string); ok {
                existingCar.VisiteDate = v
            }      
        case "transmission_type":
            if v, ok := value.(string); ok {
                existingCar.TransmissionType = v
            }
        case "accident_details":
            if v, ok := value.(string); ok {
                existingCar.AccidentDetails = v
            }
        case "air_conditioner_status":
            if v, ok := value.(string); ok {
                existingCar.AirConditionerStatus = v
            }
        case "suspension_type":
            if v, ok := value.(string); ok {
                existingCar.SuspensionType = v
            }
        case "brake_type":
            if v, ok := value.(string); ok {
                existingCar.BrakeType = v
            }
        case "tyre_wheel_info":
            if v, ok := value.(string); ok {
                existingCar.TyreWheelInfo = v
            }
        case "alarm_anti_theft":
            if v, ok := value.(bool); ok {
                existingCar.AlarmAntiTheft = v
            }
        case "gps":
            if v, ok := value.(bool); ok {
                existingCar.GPS = v
            }
        case "touchscreen":
            if v, ok := value.(bool); ok {
                existingCar.Touchscreen = v
            }
        case "bluetooth_carplay":
            if v, ok := value.(bool); ok {
                existingCar.BluetoothCarPlay = v
            }
        case "rear_camera_parking":
            if v, ok := value.(bool); ok {
                existingCar.RearCameraParking = v
            }
        case "lane_assist_emergency_brake":
            if v, ok := value.(bool); ok {
                existingCar.LaneAssistEmergencyBrake = v
            }
        case "airbags":
            if v, ok := value.(float64); ok {
                existingCar.Airbags = int(v)
            }
        case "abs":
            if v, ok := value.(bool); ok {
                existingCar.ABS = v
            }
        case "vehicle_image":
            images, ok := value.([]interface{})
            if !ok {
                return nil, fmt.Errorf("vehicle_image must be a slice of strings")
            }
            var imageStrings []string
            for _, img := range images {
                if str, ok := img.(string); ok {
                    imageStrings = append(imageStrings, str)
                } else {
                    return nil, fmt.Errorf("vehicle_image contains non-string values")
                }
            }
            existingCar.VehicleImage = imageStrings
        case "last_maintenance_date":
            if v, ok := value.(string); ok {
                existingCar.LastMaintenanceDate = v
            }
        case "next_maintenance_date":
            if v, ok := value.(string); ok {
                existingCar.NextMaintenanceDate = v
            }
        case "total_repair_cost":
            if v, ok := value.(float64); ok {
                existingCar.TotalRepairCost = v
            }
        case "warranty_expiration":
            if v, ok := value.(string); ok {
                existingCar.WarrantyExpiration = v
            }
        case "deleted":
            if v, ok := value.(bool); ok {
                existingCar.Deleted = v
            }
        }
    }

    // Update in DB
    update := bson.M{"$set": updateFields}
    _, err = r.Collection.UpdateOne(context.TODO(), bson.M{"_id": carObjID}, update)
    if err != nil {
        return nil, fmt.Errorf("failed to update car: %v", err)
    }

    return r.GetCarByID(carID)
}
func (r *CarRepository) SoftDeleteCar(carID string, userID primitive.ObjectID) error {
	objID, err := primitive.ObjectIDFromHex(carID)
	if err != nil {
		return errors.New("invalid car ID format")
	}

	filter := bson.M{"_id": objID, "user_id": userID}
	update := bson.M{"$set": bson.M{"deleted": true}}

	result, err := r.Collection.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return errors.New("car not found")
	}

	return nil
}

func (r *CarRepository) GetActiveCars(userID primitive.ObjectID) ([]models.Car, error) {
	filter := bson.M{"user_id": userID, "deleted": false}

	cursor, err := r.Collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var cars []models.Car
	if err := cursor.All(context.TODO(), &cars); err != nil {
		return nil, fmt.Errorf("failed to decode cars: %v", err)
	}

	return cars, nil
}
func (r *CarRepository) CountCars() (int64, error) {
	return r.Collection.CountDocuments(context.TODO(), bson.M{})
}
func (r *CarRepository) GroupCarsByMake() ([]bson.M, error) {
	pipeline := []bson.M{
		{"$group": bson.M{"_id": "$make", "count": bson.M{"$sum": 1}}},
		{"$project": bson.M{"make": "$_id", "count": 1, "_id": 0}}, // Rename _id to make and exclude _id
	}

	cursor, err := r.Collection.Aggregate(context.TODO(), pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var results []bson.M
	if err := cursor.All(context.TODO(), &results); err != nil {
		return nil, err
	}

	return results, nil
}
func (r *CarRepository) GroupCarsByYear() ([]bson.M, error) {
	pipeline := []bson.M{
		{"$group": bson.M{"_id": "$year", "count": bson.M{"$sum": 1}}}, // Group by year
		{"$project": bson.M{"year": "$_id", "count": 1, "_id": 0}},     // Rename _id to year and exclude _id
	}

	cursor, err := r.Collection.Aggregate(context.TODO(), pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var results []bson.M
	if err := cursor.All(context.TODO(), &results); err != nil {
		return nil, err
	}

	return results, nil
}
func (r *CarRepository) GetAllCars(ctx context.Context) ([]models.Car, error) {
    cursor, err := r.Collection.Find(ctx, bson.M{})
    if err != nil {
        return nil, fmt.Errorf("failed to retrieve cars: %v", err)
    }
    defer cursor.Close(ctx)

    var cars []models.Car
    if err = cursor.All(ctx, &cars); err != nil {
        return nil, fmt.Errorf("failed to decode cars: %v", err)
    }
    return cars, nil
}

func (r *CarRepository) FilterCars(make, model, year string) ([]models.Car, error) {
    filter := bson.M{}
    // On ne filtre en base que sur l'année (pour limiter les résultats)
    if year != "" {
        yearInt, err := strconv.Atoi(year)
        if err == nil {
            filter["year"] = yearInt
        }
    }
    cursor, err := r.Collection.Find(context.TODO(), filter)
    if err != nil {
        return nil, err
    }
    defer cursor.Close(context.TODO())

    var cars []models.Car
    if err := cursor.All(context.TODO(), &cars); err != nil {
        return nil, err
    }

    // Fuzzy filtering côté Go
    var filtered []models.Car
    for _, car := range cars {
        match := true
        if make != "" {
            if levenshtein.ComputeDistance(strings.ToLower(strings.TrimSpace(car.Make)), strings.ToLower(strings.TrimSpace(make))) > 3 {
                match = false
            }
        }
        if model != "" {
            if levenshtein.ComputeDistance(strings.ToLower(strings.TrimSpace(car.Model)), strings.ToLower(strings.TrimSpace(model))) > 3 {
                match = false
            }
        }
        if match {
            filtered = append(filtered, car)
        }
    }
    return filtered, nil
}