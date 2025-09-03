package services

import (
	"car_digital_book/models"
	"car_digital_book/repositories"
	"car_digital_book/utils"
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
)

type AuthService struct {
	UserRepo *repositories.UserRepository
	db       *mongo.Database
}

func NewAuthService(userRepo *repositories.UserRepository) *AuthService {
	return &AuthService{UserRepo: userRepo}
}

func (service *AuthService) SocialLogin(email string) (interface{}, error) {

	if !isValidEmail(email) {
		return nil, errors.New("invalid email address")
	}

	user, err := service.UserRepo.FindByEmail(email)
	if err != nil {

		newUser := &models.User{Email: email}
		_, err = service.UserRepo.Create(newUser)
		if err != nil {
			return nil, err
		}
		user = newUser
	}

	// Generate JWT token
	token, err := utils.GenerateJWT(email, user.ID)
	if err != nil {
		return nil, err
	}

	// Return user data and token
	return map[string]interface{}{
		"user":  user,
		"token": token,
	}, nil
}

func (service *AuthService) GetUserProfile(email string) (*models.User, error) {

	var user *models.User

	user, err := service.UserRepo.FindByEmail(email)
	if err != nil {

		if err == mongo.ErrNoDocuments {

			user = &models.User{
				Email:     email,
				CreatedAt: time.Now(),
			}

			_, err = service.UserRepo.Create(user)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}
	return user, nil
}

func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,4}$`)
	return emailRegex.MatchString(email)
}
func (s *AuthService) CreateUser(user *models.User) error {

	_, err := s.db.Collection("pfa").InsertOne(context.Background(), user)
	if err != nil {
		return fmt.Errorf("error inserting user: %v", err)
	}
	return nil
}
