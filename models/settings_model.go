package models

type UserSettings struct {
    NotificationsEnabled bool   `bson:"notifications_enabled" json:"notifications_enabled"`
    Language             string `bson:"language" json:"language"`
}