package quiz

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type quizRepoStub struct {
	created *Quiz
}

func (r *quizRepoStub) Create(_ context.Context, item *Quiz, _ []uuid.UUID) error {
	r.created = item
	return nil
}
func (*quizRepoStub) ListByOrganizerID(context.Context, uuid.UUID) ([]*Quiz, error) { return nil, nil }
func (*quizRepoStub) GetByID(context.Context, uuid.UUID) (*Quiz, error)             { return nil, ErrNotFound }
func (*quizRepoStub) Update(context.Context, *Quiz, *[]uuid.UUID) error             { return nil }
func (*quizRepoStub) Delete(context.Context, uuid.UUID) error                       { return nil }

func TestCreateValidation(t *testing.T) {
	tests := []struct {
		name string
		req  CreateRequest
		err  error
	}{
		{"blank title", CreateRequest{Title: "  ", DefaultTimeLimitSeconds: 30}, ErrInvalidTitle},
		{"time limit too small", CreateRequest{Title: "Quiz", DefaultTimeLimitSeconds: 4}, ErrInvalidTimeLimit},
		{"time limit too large", CreateRequest{Title: "Quiz", DefaultTimeLimitSeconds: 301}, ErrInvalidTimeLimit},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &quizRepoStub{}
			_, err := NewService(repo).Create(context.Background(), uuid.New(), tt.req)
			if !errors.Is(err, tt.err) {
				t.Fatalf("Create() error = %v, want %v", err, tt.err)
			}
			if repo.created != nil {
				t.Fatal("invalid quiz was passed to repository")
			}
		})
	}
}

func TestCreateAllowsEmptyCategoryIDs(t *testing.T) {
	repo := &quizRepoStub{}
	item, err := NewService(repo).Create(context.Background(), uuid.New(), CreateRequest{
		Title: " Quiz ", DefaultTimeLimitSeconds: 30, CategoryIDs: []uuid.UUID{},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if item.Title != "Quiz" || repo.created == nil {
		t.Fatalf("valid quiz was not normalized or created: %+v", item)
	}
}
