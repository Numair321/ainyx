package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/user/user-age-api/db/sqlc"
	"github.com/user/user-age-api/internal/models"
)

type UserRepository interface {
	CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.User, error)
	GetUserByID(ctx context.Context, id int32) (*models.User, error)
	ListUsers(ctx context.Context) ([]*models.User, error)
	UpdateUser(ctx context.Context, id int32, req *models.UpdateUserRequest) (*models.User, error)
	DeleteUser(ctx context.Context, id int32) error
}

type userRepository struct {
	queries *sqlc.Queries
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{
		queries: sqlc.New(db),
	}
}

func (r *userRepository) CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.User, error) {
	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return nil, err
	}

	user, err := r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:        user.ID,
		Name:      user.Name,
		Dob:       user.Dob,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (r *userRepository) GetUserByID(ctx context.Context, id int32) (*models.User, error) {
	user, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:        user.ID,
		Name:      user.Name,
		Dob:       user.Dob,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (r *userRepository) ListUsers(ctx context.Context) ([]*models.User, error) {
	users, err := r.queries.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*models.User, len(users))
	for i, user := range users {
		result[i] = &models.User{
			ID:        user.ID,
			Name:      user.Name,
			Dob:       user.Dob,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		}
	}

	return result, nil
}

func (r *userRepository) UpdateUser(ctx context.Context, id int32, req *models.UpdateUserRequest) (*models.User, error) {
	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return nil, err
	}

	user, err := r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		ID:   id,
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:        user.ID,
		Name:      user.Name,
		Dob:       user.Dob,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (r *userRepository) DeleteUser(ctx context.Context, id int32) error {
	return r.queries.DeleteUser(ctx, id)
}
