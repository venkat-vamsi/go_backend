package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/go-user-api/internal/logger"
	"github.com/yourusername/go-user-api/internal/models"
	"go.uber.org/zap"
)

type Repository struct {
	db *pgxpool.Pool
}

// NewRepository creates a new repository instance
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// CreateUser creates a new user in the database
func (r *Repository) CreateUser(ctx context.Context, name string, dob time.Time) (*models.User, error) {
	const query = `
		INSERT INTO users (name, dob)
		VALUES ($1, $2)
		RETURNING id, name, dob, created_at, updated_at
	`

	user := &models.User{}
	err := r.db.QueryRow(ctx, query, name, dob).
		Scan(&user.ID, &user.Name, &user.DOB, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		logger.Error("failed to create user", zap.Error(err))
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	logger.Info("user created successfully", zap.Int32("user_id", user.ID), zap.String("name", name))
	return user, nil
}

// GetUserByID retrieves a user by ID
func (r *Repository) GetUserByID(ctx context.Context, id int32) (*models.User, error) {
	const query = `
		SELECT id, name, dob, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	user := &models.User{}
	err := r.db.QueryRow(ctx, query, id).
		Scan(&user.ID, &user.Name, &user.DOB, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if err == pgx.ErrNoRows {
			logger.Warn("user not found", zap.Int32("user_id", id))
			return nil, fmt.Errorf("user not found")
		}
		logger.Error("failed to get user", zap.Error(err))
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// UpdateUser updates a user's information
func (r *Repository) UpdateUser(ctx context.Context, id int32, name string, dob time.Time) (*models.User, error) {
	const query = `
		UPDATE users
		SET name = $1, dob = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3
		RETURNING id, name, dob, created_at, updated_at
	`

	user := &models.User{}
	err := r.db.QueryRow(ctx, query, name, dob, id).
		Scan(&user.ID, &user.Name, &user.DOB, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if err == pgx.ErrNoRows {
			logger.Warn("user not found for update", zap.Int32("user_id", id))
			return nil, fmt.Errorf("user not found")
		}
		logger.Error("failed to update user", zap.Error(err))
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	logger.Info("user updated successfully", zap.Int32("user_id", id))
	return user, nil
}

// DeleteUser deletes a user from the database
func (r *Repository) DeleteUser(ctx context.Context, id int32) error {
	const query = `DELETE FROM users WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		logger.Error("failed to delete user", zap.Error(err))
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if result.RowsAffected() == 0 {
		logger.Warn("user not found for deletion", zap.Int32("user_id", id))
		return fmt.Errorf("user not found")
	}

	logger.Info("user deleted successfully", zap.Int32("user_id", id))
	return nil
}

// GetAllUsers retrieves all users with pagination
func (r *Repository) GetAllUsers(ctx context.Context, limit, offset int32) ([]*models.User, error) {
	const query = `
		SELECT id, name, dob, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		logger.Error("failed to get users", zap.Error(err))
		return nil, fmt.Errorf("failed to get users: %w", err)
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		user := &models.User{}
		if err := rows.Scan(&user.ID, &user.Name, &user.DOB, &user.CreatedAt, &user.UpdatedAt); err != nil {
			logger.Error("failed to scan user", zap.Error(err))
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		logger.Error("error iterating users", zap.Error(err))
		return nil, fmt.Errorf("error iterating users: %w", err)
	}

	return users, nil
}

// GetUserCount returns the total number of users
func (r *Repository) GetUserCount(ctx context.Context) (int64, error) {
	const query = `SELECT COUNT(*) FROM users`

	var count int64
	err := r.db.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		logger.Error("failed to get user count", zap.Error(err))
		return 0, fmt.Errorf("failed to get user count: %w", err)
	}

	return count, nil
}
