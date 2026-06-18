package service

import (
	"context"
	"errors"
	"math"
	"time"

	"go-backend-task/internal/models"
	"go-backend-task/internal/repository"
	"go-backend-task/internal/utils"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrInvalidDOB   = errors.New("date of birth must be in YYYY-MM-DD format")
	ErrFutureDOB    = errors.New("date of birth cannot be in the future")
)

type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error)
	GetUserByID(ctx context.Context, id int32) (models.UserWithAgeResponse, error)
	UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
	ListUsers(ctx context.Context, page, limit int) (models.PaginatedUsersResponse, error)
}

type DefaultUserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *DefaultUserService {
	return &DefaultUserService{repo: repo}
}

func (s *DefaultUserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return models.UserResponse{}, ErrInvalidDOB
	}

	// Validate date is not in the future
	if dob.After(time.Now().UTC()) {
		return models.UserResponse{}, ErrFutureDOB
	}

	user, err := s.repo.CreateUser(ctx, req.Name, dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Time.Format("2006-01-02"),
	}, nil
}

func (s *DefaultUserService) GetUserByID(ctx context.Context, id int32) (models.UserWithAgeResponse, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		// If SQLC returns no rows, let's map it to ErrUserNotFound
		// Using standard PGX/SQLC not found error check
		return models.UserWithAgeResponse{}, ErrUserNotFound
	}

	age := utils.CalculateAge(user.Dob.Time)

	return models.UserWithAgeResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Time.Format("2006-01-02"),
		Age:  age,
	}, nil
}

func (s *DefaultUserService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	// Check if user exists first to guarantee 404 behavior instead of 200 on non-existent records
	_, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return models.UserResponse{}, ErrUserNotFound
	}

	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return models.UserResponse{}, ErrInvalidDOB
	}

	if dob.After(time.Now().UTC()) {
		return models.UserResponse{}, ErrFutureDOB
	}

	user, err := s.repo.UpdateUser(ctx, id, req.Name, dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Time.Format("2006-01-02"),
	}, nil
}

func (s *DefaultUserService) DeleteUser(ctx context.Context, id int32) error {
	_, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return ErrUserNotFound
	}

	return s.repo.DeleteUser(ctx, id)
}

func (s *DefaultUserService) ListUsers(ctx context.Context, page, limit int) (models.PaginatedUsersResponse, error) {
	// Calculate offset
	offset := (page - 1) * limit

	users, err := s.repo.ListUsers(ctx, int32(limit), int32(offset))
	if err != nil {
		return models.PaginatedUsersResponse{}, err
	}

	total, err := s.repo.CountUsers(ctx)
	if err != nil {
		return models.PaginatedUsersResponse{}, err
	}

	var data []models.UserWithAgeResponse
	for _, u := range users {
		age := utils.CalculateAge(u.Dob.Time)
		data = append(data, models.UserWithAgeResponse{
			ID:   u.ID,
			Name: u.Name,
			DOB:  u.Dob.Time.Format("2006-01-02"),
			Age:  age,
		})
	}

	// If data is nil, return empty slice instead of null in JSON
	if data == nil {
		data = []models.UserWithAgeResponse{}
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	return models.PaginatedUsersResponse{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
		Data:       data,
	}, nil
}
