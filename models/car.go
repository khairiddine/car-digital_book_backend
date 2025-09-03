package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Car struct {
	UserID primitive.ObjectID `bson:"user_id" json:"user_id"`
	ID     primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`

	// 1. Vehicle Overview
	Make           string `bson:"make" json:"make"`
	Model          string `bson:"model" json:"model"`
	Year           int    `bson:"year" json:"year"`
	Type           string `bson:"type" json:"type"` // SUV, Berline, etc.
	Color          string `bson:"color" json:"color"`
	Condition      string `bson:"condition" json:"condition"` // Occasion/Neuf
	NumberOfOwners int    `bson:"number_of_owners" json:"number_of_owners"`
	PreviousUsage  string `bson:"previous_usage" json:"previous_usage"` // Personnel/Commercial/Location
	BodyType       string `bson:"body_type" json:"body_type"`
	// 2. Engine & Performance
	EnginePower        string  `bson:"engine_power" json:"engine_power"`
    VignetteDate		string  `bson:"vignette_date" json:"vignette_date"`
    VisiteDate		string  `bson:"visite_date" json:"visite_date"`
	EngineDisplacement string  `bson:"engine_displacement" json:"engine_displacement"`
	NumberOfCylinders  int     `bson:"number_of_cylinders" json:"number_of_cylinders"`
	CurrentMileage     float64 `bson:"current_mileage" json:"current_mileage"`

	FuelType           string  `bson:"fuel_type" json:"fuel_type"`
	EstimatedRange     string  `bson:"estimated_range" json:"estimated_range"`

	// 3. Registration & Identification
	RegistrationPlate  string `bson:"registration_plate" json:"registration_plate"`
	InspectionValidity string `bson:"inspection_validity" json:"inspection_validity"`
	InsuranceExpiry    string `bson:"insurance_expiry" json:"insurance_expiry"`
	VIN                string `bson:"vin" json:"vin"`

	// 5. Other Services & Vehicle Status

	AccidentStatus       bool   `bson:"accident_status" json:"accident_status"`
	GearboxType          string `bson:"gearbox_type" json:"gearbox_type"`
	TransmissionType     string `bson:"transmission_type" json:"transmission_type"`
	AccidentDetails      string `bson:"accident_details" json:"accident_details"`
	AirConditionerStatus string `bson:"air_conditioner_status" json:"air_conditioner_status"` // fonctionne/réparer
	SuspensionType       string `bson:"suspension_type" json:"suspension_type"`
	BrakeType            string `bson:"brake_type" json:"brake_type"`
	TyreWheelInfo        string `bson:"tyre_wheel_info" json:"tyre_wheel_info"`
	AlarmAntiTheft       bool   `bson:"alarm_anti_theft" json:"alarm_anti_theft"`

	// 6. Features & Technology
	GPS                      bool `bson:"gps" json:"gps"`
	Touchscreen              bool `bson:"touchscreen" json:"touchscreen"`
	BluetoothCarPlay         bool `bson:"bluetooth_carplay" json:"bluetooth_carplay"`
	RearCameraParking        bool `bson:"rear_camera_parking" json:"rear_camera_parking"`
	LaneAssistEmergencyBrake bool `bson:"lane_assist_emergency_brake" json:"lane_assist_emergency_brake"`
	Airbags                  int  `bson:"airbags" json:"airbags"`
	ABS                      bool `bson:"abs" json:"abs"`

	//commun fields

	VehicleImage        []string `bson:"vehicle_image" json:"vehicle_image"`
	LastMaintenanceDate string   `bson:"last_maintenance_date" json:"last_maintenance_date"`
	NextMaintenanceDate string   `bson:"next_maintenance_date" json:"next_maintenance_date"`
	TotalRepairCost     float64  `bson:"total_repair_cost" json:"total_repair_cost"`
	WarrantyExpiration  string   `bson:"warranty_expiration" json:"warranty_expiration"`
	Deleted             bool     `bson:"deleted" json:"deleted"`
}
