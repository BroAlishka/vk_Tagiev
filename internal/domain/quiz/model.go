package quiz

import (
	"time"

	"github.com/google/uuid"

	"quiz-backend/internal/domain/category"
)

type Status string

const (
	StatusDraft     Status = "draft"
	StatusPublished Status = "published"
	StatusArchived  Status = "archived"
)

func IsValidStatus(status Status) bool {
	return status == StatusDraft || status == StatusPublished || status == StatusArchived
}

type Quiz struct {
	ID                      uuid.UUID           `json:"id"`
	OrganizerID             uuid.UUID           `json:"organizer_id"`
	Title                   string              `json:"title"`
	Description             *string             `json:"description"`
	Status                  Status              `json:"status"`
	DefaultTimeLimitSeconds int                 `json:"default_time_limit_seconds"`
	Categories              []category.Category `json:"categories"`
	CreatedAt               time.Time           `json:"created_at"`
	UpdatedAt               time.Time           `json:"updated_at"`
}
