package identity

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type identityRepoStub struct {
	created *User
}

func (r *identityRepoStub) Create(_ context.Context, user *User) error {
	r.created = user
	return nil
}

func (r *identityRepoStub) GetByEmail(context.Context, string) (*User, error) {
	return nil, ErrUserNotFound
}

func (r *identityRepoStub) GetByID(context.Context, uuid.UUID) (*User, error) {
	return nil, ErrUserNotFound
}

type tokenGeneratorStub struct{}

func (tokenGeneratorStub) Generate(uuid.UUID, string) (string, error) { return "token", nil }

func TestRegisterValidation(t *testing.T) {
	tests := []struct {
		name string
		req  RegisterRequest
		err  error
	}{
		{"invalid email", RegisterRequest{Email: "invalid", Password: "123456", Name: "User", Role: "participant"}, ErrInvalidEmail},
		{"short password", RegisterRequest{Email: "user@example.com", Password: "12345", Name: "User", Role: "participant"}, ErrInvalidPassword},
		{"blank name", RegisterRequest{Email: "user@example.com", Password: "123456", Name: "   ", Role: "participant"}, ErrInvalidName},
		{"invalid role", RegisterRequest{Email: "user@example.com", Password: "123456", Name: "User", Role: "admin"}, ErrInvalidRole},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &identityRepoStub{}
			service := NewService(repo, tokenGeneratorStub{})
			_, err := service.Register(context.Background(), tt.req)
			if !errors.Is(err, tt.err) {
				t.Fatalf("Register() error = %v, want %v", err, tt.err)
			}
			if repo.created != nil {
				t.Fatal("invalid user was passed to repository")
			}
		})
	}
}

func TestRegisterNormalizesUserAndHashesPassword(t *testing.T) {
	repo := &identityRepoStub{}
	service := NewService(repo, tokenGeneratorStub{})
	user, err := service.Register(context.Background(), RegisterRequest{
		Email: "  User@Example.COM ", Password: "secret", Name: "  User  ", Role: "organizer",
	})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if user.Email != "user@example.com" || user.Name != "User" {
		t.Fatalf("user was not normalized: %+v", user)
	}
	if user.PasswordHash == "secret" || user.PasswordHash == "" {
		t.Fatal("password was not hashed")
	}
}
