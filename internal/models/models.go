package models

import (
	"time"
)

// User represents a user in the database
type User struct {
	ID        int32     `db:"id" json:"id"`
	Name      string    `db:"name" json:"name"`
	DOB       time.Time `db:"dob" json:"dob"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

// UserResponse is the response DTO for User
type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"` // YYYY-MM-DD format
	Age  int    `json:"age,omitempty"`
}

// CreateUserRequest is the request body for creating a user
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
	DOB  string `json:"dob" validate:"required,dob"`
}

// UpdateUserRequest is the request body for updating a user
type UpdateUserRequest struct {
	Name string `json:"name" validate:"omitempty,min=2,max=100"`
	DOB  string `json:"dob" validate:"omitempty,dob"`
}

// PaginatedUsersResponse is the response DTO for paginated users
type PaginatedUsersResponse struct {
	Data       []UserResponse `json:"data"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}

// ErrorResponse is the standard error response format
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}
