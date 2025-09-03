package models

import "time"

type ChatMessage struct {
    ID        string    `json:"id" bson:"_id,omitempty"`
    UserID    string    `json:"user_id" bson:"user_id"`
    Question  string    `json:"question" bson:"question"`
    Response  string    `json:"response" bson:"response"`
    CreatedAt time.Time `json:"created_at" bson:"created_at"`
}
