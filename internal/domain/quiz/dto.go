package quiz

import "github.com/google/uuid"

type CreateRequest struct {
	Title                   string      `json:"title" binding:"required"`
	Description             *string     `json:"description"`
	DefaultTimeLimitSeconds int         `json:"default_time_limit_seconds" binding:"required"`
	CategoryIDs             []uuid.UUID `json:"category_ids"`
}

type UpdateRequest struct {
	Title                   *string      `json:"title"`
	Description             *string      `json:"description"`
	Status                  *string      `json:"status"`
	DefaultTimeLimitSeconds *int         `json:"default_time_limit_seconds"`
	CategoryIDs             *[]uuid.UUID `json:"category_ids"`
}
