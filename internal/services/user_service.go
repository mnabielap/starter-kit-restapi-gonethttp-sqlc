package services

import (
	"context"
	"errors"
	"strings"

	"starter-kit-restapi-gonethttp-sqlc/internal/database"
	"starter-kit-restapi-gonethttp-sqlc/internal/dto"
	"starter-kit-restapi-gonethttp-sqlc/pkg/hasher"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type UserService interface {
	CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error)
	GetUsers(ctx context.Context, filters dto.UserListFilters) ([]dto.UserResponse, int64, error)
	UpdateUser(ctx context.Context, id uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

type userService struct {
	q *database.Queries
}

func NewUserService(q *database.Queries) UserService {
	return &userService{q: q}
}

func (s *userService) CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error) {
	hashedPwd, err := hasher.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	role := "user"
	if req.Role != "" {
		role = req.Role
	}

	args := database.CreateUserParams{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPwd,
		Role:     role,
	}

	user, err := s.q.CreateUser(ctx, args)
	if err != nil {
		return nil, err
	}

	return s.mapToResponse(user), nil
}

func (s *userService) GetUserByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error) {
	pgID := pgtype.UUID{Bytes: id, Valid: true}

	user, err := s.q.GetUserByID(ctx, pgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return s.mapToResponse(user), nil
}

func (s *userService) GetUsers(ctx context.Context, filters dto.UserListFilters) ([]dto.UserResponse, int64, error) {
	if filters.Search != "" {
		isUUID := false
		if _, err := uuid.Parse(filters.Search); err == nil {
			isUUID = true
		}

		if filters.Scope == "id" || (filters.Scope == "all" && isUUID) || (filters.Scope == "" && isUUID) {
			if isUUID {
				id, _ := uuid.Parse(filters.Search)
				pgID := pgtype.UUID{Bytes: id, Valid: true}
				
				user, err := s.q.GetUserByID(ctx, pgID)
				if err != nil {
					return []dto.UserResponse{}, 0, nil
				}
				return []dto.UserResponse{*s.mapToResponse(user)}, 1, nil
			} else if filters.Scope == "id" {
				return []dto.UserResponse{}, 0, nil
			}
		}
	}

	// NORMAL CASE: List Filtered
	offset := (filters.Page - 1) * filters.Limit

	// Sort Params
	sortCol := "created_at"
	sortDir := "desc"
	if filters.SortBy != "" {
		parts := strings.Split(filters.SortBy, ":")
		if len(parts) > 0 { sortCol = parts[0] }
		if len(parts) > 1 { sortDir = strings.ToLower(parts[1]) }
	}

	// 1. Get Count
	// Now passing simple strings. Empty string means "no filter".
	countArgs := database.CountUsersFilteredParams{
		RoleFilter: filters.Role,
		Scope:      filters.Scope,
		Search:     filters.Search,
	}
	total, err := s.q.CountUsersFiltered(ctx, countArgs)
	if err != nil {
		return nil, 0, err
	}

	// 2. Get Data
	listArgs := database.ListUsersFilteredParams{
		Limit:         int32(filters.Limit),
		Offset:        int32(offset),
		RoleFilter:    filters.Role,
		Scope:         filters.Scope,
		Search:        filters.Search,
		SortColumn:    sortCol,
		SortDirection: sortDir,
	}

	users, err := s.q.ListUsersFiltered(ctx, listArgs)
	if err != nil {
		return nil, 0, err
	}

	var response []dto.UserResponse
	for _, u := range users {
		response = append(response, *s.mapToResponse(u))
	}

	return response, total, nil
}

func (s *userService) UpdateUser(ctx context.Context, id uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error) {
	pgID := pgtype.UUID{Bytes: id, Valid: true}

	current, err := s.q.GetUserByID(ctx, pgID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	var newName, newEmail, newPwd string
	
	if req.Name != nil { newName = *req.Name } else { newName = current.Name }
	if req.Email != nil { newEmail = *req.Email } else { newEmail = current.Email }
	
	if req.Password != nil {
		p, err := hasher.HashPassword(*req.Password)
		if err != nil { return nil, err }
		newPwd = p
	} else {
		newPwd = current.Password
	}

	updated, err := s.q.UpdateUser(ctx, database.UpdateUserParams{
		ID:              pgID,
		Name:            newName,
		Email:           newEmail,
		Password:        newPwd,
		IsEmailVerified: current.IsEmailVerified,
	})
	if err != nil {
		return nil, err
	}

	return s.mapToResponse(updated), nil
}

func (s *userService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	pgID := pgtype.UUID{Bytes: id, Valid: true}
	return s.q.DeleteUser(ctx, pgID)
}

func (s *userService) mapToResponse(u database.User) *dto.UserResponse {
	uid := uuid.UUID(u.ID.Bytes)

	return &dto.UserResponse{
		ID:              uid,
		Name:            u.Name,
		Email:           u.Email,
		Role:            u.Role,
		IsEmailVerified: u.IsEmailVerified,
		CreatedAt:       u.CreatedAt.Time,
		UpdatedAt:       u.UpdatedAt.Time,
	}
}