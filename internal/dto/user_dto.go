package dto

import (
	"time"

	"github.com/google/uuid"
)

// CreateUserRequest defines the body for creating a new user
type CreateUserRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Role     string `json:"role" validate:"omitempty,oneof=user admin"` 
}

// UpdateUserRequest defines the body for updating a user (pointers allow partial updates)
type UpdateUserRequest struct {
	Name     *string `json:"name,omitempty" validate:"omitempty,min=2"`
	Email    *string `json:"email,omitempty" validate:"omitempty,email"`
	Password *string `json:"password,omitempty" validate:"omitempty,min=8"`
}

// UserResponse is the clean response object (no passwords)
type UserResponse struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	Email           string    `json:"email"`
	Role            string    `json:"role"`
	IsEmailVerified bool      `json:"is_email_verified"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// UserListFilters holds query parameters for searching/filtering
type UserListFilters struct {
	Search string
	Scope  string
	Role   string
	SortBy string
	Page   int
	Limit  int
}