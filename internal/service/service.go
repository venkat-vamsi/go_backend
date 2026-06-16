package service

import (
	"context"
	"fmt"
	"time"

	"github.com/yourusername/go-user-api/internal/logger"
	"github.com/yourusername/go-user-api/internal/models"
	"github.com/yourusername/go-user-api/internal/repository"
	"go.uber.org/zap"
)

type UserService struct {
	repo *repository.Repository
}

// NewUserService creates a new user service
func NewUserService(repo *repository.Repository) *UserService {
	return &UserService{repo: repo}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.UserResponse, error) {
	// Parse DOB
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		logger.Error("invalid dob format", zap.String("dob", req.DOB))
		return nil, fmt.Errorf("invalid date format, use YYYY-MM-DD")
	}

	// Create user in repository
	user, err := s.repo.CreateUser(ctx, req.Name, dob)
	if err != nil {
		logger.Error("service: create user failed", zap.Error(err))
		return nil, err
	}

	logger.Info("service: user created", zap.Int32("user_id", user.ID))
	return user.ToUserResponse(), nil
}

// GetUserByID retrieves a user by ID with calculated age
func (s *UserService) GetUserByID(ctx context.Context, id int32) (*models.UserResponse, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		logger.Error("service: get user failed", zap.Error(err))
		return nil, err
	}

	logger.Info("service: user retrieved", zap.Int32("user_id", id))
	return user.ToUserResponse(), nil
}

// UpdateUser updates a user
func (s *UserService) UpdateUser(ctx context.Context, id int32, req *models.UpdateUserRequest) (*models.UserResponse, error) {
	// Get existing user first
	existingUser, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		logger.Error("service: get existing user failed", zap.Error(err))
		return nil, err
	}

	// Use existing values if not provided in request
	name := req.Name
	if name == "" {
		name = existingUser.Name
	}

	dob := existingUser.DOB
	if req.DOB != "" {
		parsedDOB, err := time.Parse("2006-01-02", req.DOB)
		if err != nil {
			logger.Error("invalid dob format", zap.String("dob", req.DOB))
			return nil, fmt.Errorf("invalid date format, use YYYY-MM-DD")
		}
		dob = parsedDOB
	}

	// Update user
	user, err := s.repo.UpdateUser(ctx, id, name, dob)
	if err != nil {
		logger.Error("service: update user failed", zap.Error(err))
		return nil, err
	}

	logger.Info("service: user updated", zap.Int32("user_id", id))
	return user.ToUserResponse(), nil
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(ctx context.Context, id int32) error {
	if err := s.repo.DeleteUser(ctx, id); err != nil {
		logger.Error("service: delete user failed", zap.Error(err))
		return err
	}

	logger.Info("service: user deleted", zap.Int32("user_id", id))
	return nil
}

// GetAllUsers retrieves all users with pagination
func (s *UserService) GetAllUsers(ctx context.Context, page, pageSize int) (*models.PaginatedUsersResponse, error) {
	// Validate page and pageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// Calculate offset
	offset := int32((page - 1) * pageSize)
	limit := int32(pageSize)

	// Get users
	users, err := s.repo.GetAllUsers(ctx, limit, offset)
	if err != nil {
		logger.Error("service: get all users failed", zap.Error(err))
		return nil, err
	}

	// Get total count
	total, err := s.repo.GetUserCount(ctx)
	if err != nil {
		logger.Error("service: get user count failed", zap.Error(err))
		return nil, err
	}

	// Convert to response DTOs
	userResponses := make([]models.UserResponse, 0)
	for _, user := range users {
		userResponses = append(userResponses, *user.ToUserResponse())
	}

	// Calculate total pages
	totalPages := (int(total) + pageSize - 1) / pageSize

	logger.Info("service: users retrieved", zap.Int("count", len(userResponses)), zap.Int("page", page))

	return &models.PaginatedUsersResponse{
		Data:       userResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}
