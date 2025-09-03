package services

import (
	"car_digital_book/models"
	"context"
	"fmt"

	"firebase.google.com/go/messaging"
)

type NotificationService interface {
	SendNotification(notification models.Notifications) error
}

type notificationService struct {
	fcmClient *messaging.Client
}

func NewNotificationService(client *messaging.Client) NotificationService {
	return &notificationService{fcmClient: client}
}
func (s *notificationService) SendNotification(notification models.Notifications) error {
	fmt.Printf("Sending notification: %+v\n", notification)

	ctx := context.Background()

	if len(notification.Tokens) == 0 {
		return fmt.Errorf("no tokens provided")
	}
	token := notification.Tokens[0]

	msg := &messaging.Message{
		Notification: &messaging.Notification{
			Title: notification.Title,
			Body:  notification.Body,
		},
		Token: token,
	}

	fmt.Printf("FCM Message: %+v\n", msg)

	resp, err := s.fcmClient.Send(ctx, msg)
	if err != nil {
		fmt.Printf("Error sending notification: %v\n", err)
		return fmt.Errorf("failed to send notification: %v", err)
	}

	fmt.Printf("Successfully sent notification: %s\n", resp)
	return nil
}
