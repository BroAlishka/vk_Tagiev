package identity

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"quiz-backend/internal/pkg/password"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidEmail       = errors.New("invalid email")
	ErrInvalidPassword    = errors.New("password must be at least 6 characters")
	ErrInvalidName        = errors.New("name must not be empty")
	ErrInvalidRole        = errors.New("invalid role")
)

var requestValidator = validator.New()

type TokenGenerator interface {
	Generate(userID uuid.UUID, role string) (string, error)
}

type Service struct {
	repo   Repository
	tokens TokenGenerator
}

func NewService(repo Repository, tokens TokenGenerator) *Service {
	return &Service{
		repo:   repo,
		tokens: tokens,
	}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*User, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if err := requestValidator.Var(email, "required,email"); err != nil {
		return nil, ErrInvalidEmail
	}
	if utf8.RuneCountInString(req.Password) < 6 {
		return nil, ErrInvalidPassword
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrInvalidName
	}

	role := Role(strings.TrimSpace(req.Role))
	if !IsValidRole(role) {
		return nil, ErrInvalidRole
	}

	passwordHash, err := password.Hash(req.Password)
	if err != nil {
		return nil, err
	}

	user := &User{
		Email:        email,
		PasswordHash: passwordHash,
		Name:         name,
		Role:         role,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (string, *User, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return "", nil, ErrInvalidCredentials
		}

		return "", nil, err
	}

	if !password.Compare(user.PasswordHash, req.Password) {
		return "", nil, ErrInvalidCredentials
	}

	accessToken, err := s.tokens.Generate(user.ID, string(user.Role))
	if err != nil {
		return "", nil, err
	}

	return accessToken, user, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	return s.repo.GetByID(ctx, id)
}
