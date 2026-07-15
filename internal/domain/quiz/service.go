package quiz

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
)

var (
	ErrForbidden        = errors.New("forbidden")
	ErrInvalidTitle     = errors.New("title must not be empty")
	ErrInvalidTimeLimit = errors.New("default_time_limit_seconds must be between 5 and 300")
	ErrInvalidStatus    = errors.New("invalid status")
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, organizerID uuid.UUID, req CreateRequest) (*Quiz, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, ErrInvalidTitle
	}

	if !isValidTimeLimit(req.DefaultTimeLimitSeconds) {
		return nil, ErrInvalidTimeLimit
	}

	item := &Quiz{
		OrganizerID:             organizerID,
		Title:                   title,
		Description:             normalizeOptionalString(req.Description),
		DefaultTimeLimitSeconds: req.DefaultTimeLimitSeconds,
	}

	if err := s.repo.Create(ctx, item, req.CategoryIDs); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *Service) ListMine(ctx context.Context, organizerID uuid.UUID) ([]*Quiz, error) {
	return s.repo.ListByOrganizerID(ctx, organizerID)
}

func (s *Service) Get(ctx context.Context, id, currentUserID uuid.UUID, currentUserRole string) (*Quiz, error) {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if item.Status == StatusPublished {
		return item, nil
	}

	if currentUserRole == "organizer" && item.OrganizerID == currentUserID {
		return item, nil
	}

	return nil, ErrForbidden
}

func (s *Service) Update(ctx context.Context, id, organizerID uuid.UUID, req UpdateRequest) (*Quiz, error) {
	item, err := s.getOwned(ctx, id, organizerID)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return nil, ErrInvalidTitle
		}

		item.Title = title
	}

	if req.Description != nil {
		item.Description = normalizeOptionalString(req.Description)
	}

	if req.Status != nil {
		status := Status(strings.TrimSpace(*req.Status))
		if !IsValidStatus(status) {
			return nil, ErrInvalidStatus
		}

		item.Status = status
	}

	if req.DefaultTimeLimitSeconds != nil {
		if !isValidTimeLimit(*req.DefaultTimeLimitSeconds) {
			return nil, ErrInvalidTimeLimit
		}

		item.DefaultTimeLimitSeconds = *req.DefaultTimeLimitSeconds
	}

	if err := s.repo.Update(ctx, item, req.CategoryIDs); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *Service) Delete(ctx context.Context, id, organizerID uuid.UUID) error {
	_, err := s.getOwned(ctx, id, organizerID)
	if err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) getOwned(ctx context.Context, id, organizerID uuid.UUID) (*Quiz, error) {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item.OrganizerID != organizerID {
		return nil, ErrForbidden
	}
	return item, nil
}

func normalizeOptionalString(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

func isValidTimeLimit(value int) bool {
	return value >= 5 && value <= 300
}
