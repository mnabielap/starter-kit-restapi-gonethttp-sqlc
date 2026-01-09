package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"starter-kit-restapi-gonethttp-sqlc/internal/database"
	"starter-kit-restapi-gonethttp-sqlc/internal/dto"
	"starter-kit-restapi-gonethttp-sqlc/pkg/hasher"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserService interface {
	CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error)
	GetUsers(ctx context.Context, filters dto.UserListFilters) ([]dto.UserResponse, int64, error)
	UpdateUser(ctx context.Context, id uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

type userService struct {
	q  *database.Queries
	db *pgxpool.Pool
}

func NewUserService(q *database.Queries, db *pgxpool.Pool) UserService {
	return &userService{q: q, db: db}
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
	// Convert google/uuid -> pgtype.UUID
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
	// Base Query
	baseQuery := "SELECT id, name, email, password, role, is_email_verified, created_at, updated_at FROM users WHERE 1=1"
	countQuery := "SELECT COUNT(*) FROM users WHERE 1=1"
	
	var args []interface{}
	argId := 1

	// --- FILTERING ---
	if filters.Role != "" {
		clause := fmt.Sprintf(" AND role = $%d", argId)
		baseQuery += clause
		countQuery += clause
		args = append(args, filters.Role)
		argId++
	}

	if filters.Search != "" {
		searchTerm := "%" + filters.Search + "%"
		
		switch filters.Scope {
		case "name":
			clause := fmt.Sprintf(" AND name ILIKE $%d", argId)
			baseQuery += clause
			countQuery += clause
			args = append(args, searchTerm)
			argId++
		case "email":
			clause := fmt.Sprintf(" AND email ILIKE $%d", argId)
			baseQuery += clause
			countQuery += clause
			args = append(args, searchTerm)
			argId++
		case "id":
			if _, err := uuid.Parse(filters.Search); err == nil {
				clause := fmt.Sprintf(" AND id = $%d", argId)
				baseQuery += clause
				countQuery += clause
				args = append(args, filters.Search)
				argId++
			} else {
				return []dto.UserResponse{}, 0, nil
			}
		case "all":
			fallthrough
		default:
			if _, err := uuid.Parse(filters.Search); err == nil {
				clause := fmt.Sprintf(" AND (name ILIKE $%d OR email ILIKE $%d OR id = $%d)", argId, argId, argId+1)
				baseQuery += clause
				countQuery += clause
				args = append(args, searchTerm, filters.Search)
				argId += 2
			} else {
				clause := fmt.Sprintf(" AND (name ILIKE $%d OR email ILIKE $%d)", argId, argId)
				baseQuery += clause
				countQuery += clause
				args = append(args, searchTerm)
				argId++
			}
		}
	}

	// --- SORTING ---
	sortClause := " ORDER BY created_at DESC"
	if filters.SortBy != "" {
		parts := strings.Split(filters.SortBy, ":")
		field := parts[0]
		direction := "ASC"
		if len(parts) > 1 && strings.ToLower(parts[1]) == "desc" {
			direction = "DESC"
		}
		allowed := map[string]string{
			"id": "id", "name": "name", "email": "email", 
			"role": "role", "created_at": "created_at", "createdAt": "created_at",
		}
		if dbField, ok := allowed[field]; ok {
			sortClause = fmt.Sprintf(" ORDER BY %s %s", dbField, direction)
		}
	}
	baseQuery += sortClause

	// --- PAGINATION ---
	offset := (filters.Page - 1) * filters.Limit
	limitClause := fmt.Sprintf(" LIMIT $%d OFFSET $%d", argId, argId+1)
	baseQuery += limitClause
	
	// --- EXECUTION ---
	var total int64
	err := s.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	args = append(args, filters.Limit, offset)
	rows, err := s.db.Query(ctx, baseQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []dto.UserResponse
	for rows.Next() {
		var u database.User
		err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Password, &u.Role, &u.IsEmailVerified, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, *s.mapToResponse(u))
	}

	return users, total, nil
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
	// Convert pgtype.UUID -> google/uuid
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