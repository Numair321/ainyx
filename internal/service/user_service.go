package service

import (
	"context"
	"time"

	"github.com/user/user-age-api/internal/models"
	"github.com/user/user-age-api/internal/repository"
)

type UserService interface {
	CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.UserResponse, error)
	GetUserByID(ctx context.Context, id int32) (*models.UserResponse, error)
	ListUsers(ctx context.Context) ([]*models.UserResponse, error)
	UpdateUser(ctx context.Context, id int32, req *models.UpdateUserRequest) (*models.UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{
		repo: repo,
	}
}

func (s *userService) CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.UserResponse, error) {
	user, err := s.repo.CreateUser(ctx, req)
	if err != nil {
		return nil, err
	}

	return s.mapUserToResponse(user), nil
}

func (s *userService) GetUserByID(ctx context.Context, id int32) (*models.UserResponse, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.mapUserToResponse(user), nil
}

func (s *userService) ListUsers(ctx context.Context) ([]*models.UserResponse, error) {
	users, err := s.repo.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	responses := make([]*models.UserResponse, len(users))
	for i, user := range users {
		responses[i] = s.mapUserToResponse(user)
	}

	return responses, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int32, req *models.UpdateUserRequest) (*models.UserResponse, error) {
	user, err := s.repo.UpdateUser(ctx, id, req)
	if err != nil {
		return nil, err
	}

	return s.mapUserToResponse(user), nil
}

func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	return s.repo.DeleteUser(ctx, id)
}

// mapUserToResponse converts a User model to UserResponse with calculated age
func (s *userService) mapUserToResponse(user *models.User) *models.UserResponse {
	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Format("2006-01-02"),
		Age:  calculateAge(user.Dob),
	}
}

// calculateAge calculates age from date of birth
func calculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	// Adjust if birthday hasn't occurred this year
	if now.YearDay() < dob.YearDay() {
		age--
	}

	return age
}
