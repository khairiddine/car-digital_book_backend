package repositories

import (
	"car_digital_book/models"
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var ErrNoDocuments = errors.New("no documents found")

type CarMaintenanceRepository struct {
	Collection *mongo.Collection
}

func NewCarMaintenanceRepository(db *mongo.Database) *CarMaintenanceRepository {
	return &CarMaintenanceRepository{
		Collection: db.Collection("maintenance"),
	}
}
func (r *CarMaintenanceRepository) AddCarMaintenance(vehicleID string, maintenance models.CarMaintenance) (*models.CarMaintenance, error) {
	// Convert vehicleID to ObjectID
	objID, err := primitive.ObjectIDFromHex(vehicleID)
	if err != nil {
		return nil, err
	}

	// Set the VehicleID and other fields
	maintenance.VehicleID = objID
	maintenance.ID = primitive.NewObjectID()

	// Insert the maintenance record into the database
	_, err = r.Collection.InsertOne(context.TODO(), maintenance)
	if err != nil {
		return nil, err
	}

	return &maintenance, nil
}

func (r *CarMaintenanceRepository) UpdateCarMaintenance(maintenanceID string, updates bson.M) error {
	maintenanceObjID, err := primitive.ObjectIDFromHex(maintenanceID)
	if err != nil {
		return fmt.Errorf("invalid maintenance ID: %v", err)
	}

	update := bson.M{"$set": updates}
	_, err = r.Collection.UpdateOne(context.TODO(), bson.M{"_id": maintenanceObjID}, update)
	if err != nil {
		return fmt.Errorf("failed to update maintenance: %v", err)
	}

	return nil
}
func (r *CarMaintenanceRepository) GetAllCarMaintenances(vehicleID string) ([]models.CarMaintenance, error) {

	vehicleObjID, err := primitive.ObjectIDFromHex(vehicleID)
	if err != nil {
		return nil, fmt.Errorf("invalid vehicle ID: %v", err)
	}

	filter := bson.M{"vehicleId": vehicleObjID}
	cursor, err := r.Collection.Find(context.TODO(), filter)
	fmt.Printf("Filter: %+v\n", filter)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve maintenances: %v", err)
	}
	defer cursor.Close(context.TODO())

	var maintenances []models.CarMaintenance
	if err = cursor.All(context.TODO(), &maintenances); err != nil {
		return nil, fmt.Errorf("failed to decode maintenances: %v", err)
	}

	return maintenances, nil
}

func (r *CarMaintenanceRepository) GetCarMaintenanceByID(maintenanceID string) (*models.CarMaintenance, error) {
	maintenanceObjID, err := primitive.ObjectIDFromHex(maintenanceID)
	if err != nil {
		return nil, fmt.Errorf("invalid maintenance ID: %v", err)
	}

	var maintenance models.CarMaintenance
	err = r.Collection.FindOne(context.TODO(), bson.M{"_id": maintenanceObjID}).Decode(&maintenance)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("maintenance not found")
		}
		return nil, fmt.Errorf("failed to retrieve maintenance: %v", err)
	}

	return &maintenance, nil
}
func (r *CarMaintenanceRepository) SoftDeleteCarMaintenance(maintenanceID string) error {
	maintenanceObjID, err := primitive.ObjectIDFromHex(maintenanceID)
	if err != nil {
		return fmt.Errorf("invalid maintenance ID: %v", err)
	}

	update := bson.M{"$set": bson.M{"isDeleted": true}}
	_, err = r.Collection.UpdateOne(context.TODO(), bson.M{"_id": maintenanceObjID}, update)
	if err != nil {
		return fmt.Errorf("failed to delete maintenance: %v", err)
	}

	return nil
}

func (r *CarMaintenanceRepository) GetActiveCarMaintenances(vehicleID string) ([]models.CarMaintenance, error) {
	// Convert vehicleID to ObjectID
	objID, err := primitive.ObjectIDFromHex(vehicleID)
	if err != nil {
		return nil, err
	}

	// Query for active maintenances
	filter := bson.M{"vehicleId": objID, "isDeleted": false}

	cursor, err := r.Collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var maintenances []models.CarMaintenance
	if err := cursor.All(context.TODO(), &maintenances); err != nil {
		return nil, err
	}

	return maintenances, nil
}

func (r *CarMaintenanceRepository) FilterCarMaintenances(category, item string) ([]models.CarMaintenance, error) {
	filter := bson.M{"isDeleted": false}
	if category != "" {
		filter["category"] = bson.M{"$regex": category, "$options": "i"}
	}
	if item != "" {
		filter["item"] = bson.M{"$regex": item, "$options": "i"}
	}
	cursor, err := r.Collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	var maintenances []models.CarMaintenance
	if err := cursor.All(context.TODO(), &maintenances); err != nil {
		return nil, err
	}
	return maintenances, nil
}

// ...existing code...

func (r *CarMaintenanceRepository) HardDeleteCarMaintenance(maintenanceID string) error {
	objID, err := primitive.ObjectIDFromHex(maintenanceID)
	if err != nil {
		return fmt.Errorf("invalid maintenance ID: %v", err)
	}
	result, err := r.Collection.DeleteOne(context.TODO(), bson.M{"_id": objID})
	if err != nil {
		return fmt.Errorf("failed to hard delete maintenance: %v", err)
	}
	if result.DeletedCount == 0 {
		return fmt.Errorf("maintenance record not found")
	}
	return nil
}

// ...existing code...
