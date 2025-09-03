package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type ServiceHistoryEntry struct {
	ServiceName string `json:"service_name" bson:"service_name"`
	ServiceDate string `json:"service_date" bson:"service_date"`
}

type CarMaintenance struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	VehicleID primitive.ObjectID `json:"vehicleId" bson:"vehicleId"`
	Category  string             `json:"category" bson:"category"`
	Item      string             `json:"item" bson:"item"`
	Date      string             `json:"date" bson:"date"`
	Notes     string             `json:"notes" bson:"notes"`
	IsDeleted bool               `json:"isDeleted" bson:"isDeleted"`
}
