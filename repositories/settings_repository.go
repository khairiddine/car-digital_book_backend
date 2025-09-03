package repositories

import (
	"car_digital_book/models"
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type SettingRepository interface {
    GetSettings(userID primitive.ObjectID) (*models.UserSettings, error)
    UpdateSettings(userID primitive.ObjectID, updatedSettings models.UserSettings) error
    GetNotificationStatus(userID primitive.ObjectID) (bool, error)
    UpdateNotificationStatus(userID primitive.ObjectID, notificationsEnabled bool) error
}

type SettingRepositoryImpl struct {
    collection *mongo.Collection
}

func NewSettingRepository(collection *mongo.Collection) SettingRepository {
    return &SettingRepositoryImpl{collection: collection}
}

func (repo *SettingRepositoryImpl) GetSettings(userID primitive.ObjectID) (*models.UserSettings, error) {
    var user struct {
        Settings models.UserSettings `bson:"settings"`
    }
    filter := bson.M{"_id": userID}

    err := repo.collection.FindOne(context.TODO(), filter).Decode(&user)
    if err != nil {
        if err == mongo.ErrNoDocuments {
            return nil, fmt.Errorf("user with ID %s not found", userID.Hex())
        }
        return nil, fmt.Errorf("failed to fetch settings: %v", err)
    }
    return &user.Settings, nil
}

func (repo *SettingRepositoryImpl) UpdateSettings(userID primitive.ObjectID, updatedSettings models.UserSettings) error {
    filter := bson.M{"_id": userID}
    update := bson.M{
        "$set": bson.M{
            "settings": updatedSettings,
        },
    }

    _, err := repo.collection.UpdateOne(context.TODO(), filter, update)
    return err
}

func (repo *SettingRepositoryImpl) GetNotificationStatus(userID primitive.ObjectID) (bool, error) {
    var user struct {
        Settings struct {
            NotificationsEnabled bool `bson:"notifications_enabled"`
        } `bson:"settings"`
    }
    filter := bson.M{"_id": userID}

    err := repo.collection.FindOne(context.TODO(), filter).Decode(&user)
    if err != nil {
        return false, err
    }
    return user.Settings.NotificationsEnabled, nil
}


func (repo *SettingRepositoryImpl) UpdateNotificationStatus(userID primitive.ObjectID, notificationsEnabled bool) error {
    filter := bson.M{"_id": userID}
    update := bson.M{
        "$set": bson.M{
            "settings.notifications_enabled": notificationsEnabled,
        },
    }

    _, err := repo.collection.UpdateOne(context.TODO(), filter, update)
    return err
}