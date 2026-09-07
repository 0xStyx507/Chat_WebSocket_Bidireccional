package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/example/chat-websocket-bidireccional/backend/internal/users"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailTaken         = errors.New("email already registered")
)

type Service struct {
	repository   users.Repository
	tokens       *TokenManager
	secureCookie bool
}

type AuthenticatedUser struct {
	ID          uuid.UUID `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Token       string    `json:"-"`
}

func NewService(repository users.Repository, jwtSecret string, secureCookie bool) *Service {
	return &Service{repository: repository, tokens: NewTokenManager(jwtSecret), secureCookie: secureCookie}
}

func (s *Service) SecureCookie() bool {
	return s.secureCookie
}

func (s *Service) Register(ctx context.Context, email, displayName, password string) (AuthenticatedUser, error) {
	email, displayName, err := validateInput(email, displayName, password)
	if err != nil {
		return AuthenticatedUser{}, err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return AuthenticatedUser{}, err
	}
	user, err := s.repository.Create(ctx, email, displayName, hash)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
			return AuthenticatedUser{}, ErrEmailTaken
		}
		return AuthenticatedUser{}, err
	}
	roles, err := s.repository.Roles(ctx, user.ID)
	if err != nil {
		return AuthenticatedUser{}, err
	}
	return s.authenticated(user, roles)
}

func (s *Service) Login(ctx context.Context, email, password string) (AuthenticatedUser, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := s.repository.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AuthenticatedUser{}, ErrInvalidCredentials
		}
		return AuthenticatedUser{}, err
	}
	valid, err := VerifyPassword(password, user.PasswordHash)
	if err != nil || !valid {
		return AuthenticatedUser{}, ErrInvalidCredentials
	}
	roles, err := s.repository.Roles(ctx, user.ID)
	if err != nil {
		return AuthenticatedUser{}, err
	}
	return s.authenticated(user, roles)
}

func (s *Service) authenticated(user users.User, roles []string) (AuthenticatedUser, error) {
	token, err := s.tokens.Issue(user.ID, roles)
	if err != nil {
		return AuthenticatedUser{}, fmt.Errorf("issue access token: %w", err)
	}
	return AuthenticatedUser{ID: user.ID, Email: user.Email, DisplayName: user.DisplayName, Token: token}, nil
}

func validateInput(email, displayName, password string) (string, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	displayName = strings.TrimSpace(displayName)
	if _, err := mail.ParseAddress(email); err != nil {
		return "", "", errors.New("email is invalid")
	}
	if len(displayName) < 2 || len(displayName) > 80 {
		return "", "", errors.New("display_name must have between 2 and 80 characters")
	}
	if len(password) < 8 || len(password) > 128 {
		return "", "", errors.New("password must have between 8 and 128 characters")
	}
	return email, displayName, nil
}
