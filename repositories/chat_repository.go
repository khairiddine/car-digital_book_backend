package repositories

import (
	"car_digital_book/models"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)



type ChatMessage struct {
	Collection *mongo.Collection
}

func ChatRepository(db *mongo.Database) *ChatMessage {
	return &ChatMessage{
		Collection: db.Collection("pfa"),
	}
}


func (r *ChatMessage) AddChatMessage(chatMessage models.ChatMessage) error {
	_, err := r.Collection.InsertOne(context.TODO(), chatMessage)
	if err != nil {
		return err
	}
	return nil
}


func (r *ChatMessage) GetChatHistory(userID string) ([]models.ChatMessage, error) {
	var messages []models.ChatMessage
	cursor, err := r.Collection.Find(context.TODO(), bson.M{"user_id": userID}, options.Find().SetSort(bson.M{"created_at": -1}).SetLimit(10))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	for cursor.Next(context.TODO()) {
		var message models.ChatMessage
		if err := cursor.Decode(&message); err != nil {
			continue
		}
		messages = append(messages, message)
	}
	return messages, nil
}