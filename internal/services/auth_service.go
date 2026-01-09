package services

import (
	"context"
	"errors"
	"time"

	"starter-kit-restapi-gonethttp-sqlc/internal/config"
	"starter-kit-restapi-gonethttp-sqlc/internal/database"
	"starter-kit-restapi-gonethttp-sqlc/internal/dto"
	"starter-kit-restapi-gonethttp-sqlc/pkg/auth"
	"starter-kit-restapi-gonethttp-sqlc/pkg/hasher"
	"starter-kit-restapi-gonethttp-sqlc/pkg/logger"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type AuthService interface {
	Register(ctx context.Context, req dto.RegisterRequest) (*dto.AuthResponse, error)
	Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error)
}

type authService struct {
	q     *database.Queries
	cfg   *config.Config
	email EmailService
}

func NewAuthService(q *database.Queries, cfg *config.Config, email EmailService) AuthService {
	return &authService{q: q, cfg: cfg, email: email}
}

func (s *authService) Register(ctx context.Context, req dto.RegisterRequest) (*dto.AuthResponse, error) {
	_, err := s.q.GetUserByEmail(ctx, req.Email)
	if err == nil {
		return nil, errors.New("email already registered")
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err 
	}

	hashedPwd, err := hasher.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Force Role "user"
	user, err := s.q.CreateUser(ctx, database.CreateUserParams{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPwd,
		Role:     "user", 
	})
	if err != nil {
		return nil, err
	}

	return s.generateAuthResponse(ctx, user)
}

func (s *authService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	user, err := s.q.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("invalid email or password")
		}
		return nil, err
	}

	if !hasher.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("invalid email or password")
	}

	return s.generateAuthResponse(ctx, user)
}

func (s *authService) generateAuthResponse(ctx context.Context, user database.User) (*dto.AuthResponse, error) {
	userUUID := uuid.UUID(user.ID.Bytes)

	// Access Token
	accessDur := time.Duration(s.cfg.JWT.AccessExpirationMinutes) * time.Minute
	accessToken, accessExp, err := auth.GenerateJWT(userUUID, "access", accessDur, s.cfg.JWT.Secret)
	if err != nil {
		return nil, err
	}

	// Refresh Token
	refreshDur := time.Duration(s.cfg.JWT.RefreshExpirationDays) * 24 * time.Hour
	refreshToken, refreshExp, err := auth.GenerateJWT(userUUID, "refresh", refreshDur, s.cfg.JWT.Secret)
	if err != nil {
		return nil, err
	}

	// Store Refresh Token in DB
	pgTimeStamp := pgtype.Timestamp{Time: refreshExp, Valid: true}
	
	_, err = s.q.CreateToken(ctx, database.CreateTokenParams{
		UserID:    user.ID,
		Token:     refreshToken,
		Type:      "refresh",
		ExpiresAt: pgTimeStamp,
	})
	
	if err != nil {
		logger.Log.Error("Failed to save refresh token", "error", err)
		return nil, errors.New("failed to generate session")
	}

	return &dto.AuthResponse{
		User: dto.UserResponse{
			ID:              userUUID,
			Name:            user.Name,
			Email:           user.Email,
			Role:            user.Role,
			IsEmailVerified: user.IsEmailVerified,
			CreatedAt:       user.CreatedAt.Time,
			UpdatedAt:       user.UpdatedAt.Time,
		},
		Tokens: dto.TokenResponse{
			Access: dto.TokenDetail{
				Token:   accessToken,
				Expires: accessExp,
			},
			Refresh: dto.TokenDetail{
				Token:   refreshToken,
				Expires: refreshExp,
			},
		},
	}, nil
}