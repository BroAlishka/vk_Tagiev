package question

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"quiz-backend/internal/domain/category"
)

type CreateRequest struct {
	CategoryID       *uuid.UUID            `json:"category_id"`
	Text             string                `json:"text" binding:"required"`
	ImageURL         *string               `json:"image_url"`
	Type             string                `json:"type" binding:"required"`
	TimeLimitSeconds *int                  `json:"time_limit_seconds"`
	Position         int                   `json:"position" binding:"required"`
	Points           int                   `json:"points" binding:"required"`
	Options          []AnswerOptionRequest `json:"options" binding:"required"`
}

type AnswerOptionRequest struct {
	Text      string `json:"text" binding:"required"`
	IsCorrect bool   `json:"is_correct"`
	Position  int    `json:"position" binding:"required"`
}

type UpdateRequest struct {
	CategoryID       optional[uuid.UUID]             `json:"category_id"`
	Text             optional[string]                `json:"text"`
	ImageURL         optional[string]                `json:"image_url"`
	Type             optional[string]                `json:"type"`
	TimeLimitSeconds optional[int]                   `json:"time_limit_seconds"`
	Position         optional[int]                   `json:"position"`
	Points           optional[int]                   `json:"points"`
	Options          optional[[]AnswerOptionRequest] `json:"options"`
}

type optional[T any] struct {
	Value *T
	Set   bool
}

func (o *optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	if string(data) == "null" {
		return nil
	}
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	o.Value = &value
	return nil
}

type Response struct {
	ID               uuid.UUID          `json:"id"`
	QuizID           uuid.UUID          `json:"quiz_id"`
	Category         *category.Category `json:"category"`
	Text             string             `json:"text"`
	ImageURL         *string            `json:"image_url"`
	Type             Type               `json:"type"`
	TimeLimitSeconds *int               `json:"time_limit_seconds"`
	Position         int                `json:"position"`
	Points           int                `json:"points"`
	Options          []OptionResponse   `json:"options"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

type OptionResponse struct {
	ID         uuid.UUID `json:"id"`
	QuestionID uuid.UUID `json:"question_id"`
	Text       string    `json:"text"`
	IsCorrect  *bool     `json:"is_correct,omitempty"`
	Position   int       `json:"position"`
}

func NewResponse(item *Question, includeCorrectAnswers bool) Response {
	return Response{
		ID:               item.ID,
		QuizID:           item.QuizID,
		Category:         item.Category,
		Text:             item.Text,
		ImageURL:         item.ImageURL,
		Type:             item.Type,
		TimeLimitSeconds: item.TimeLimitSeconds,
		Position:         item.Position,
		Points:           item.Points,
		Options:          NewOptionListResponse(item.Options, includeCorrectAnswers),
		CreatedAt:        item.CreatedAt,
		UpdatedAt:        item.UpdatedAt,
	}
}

func NewListResponse(items []*Question, includeCorrectAnswers bool) []Response {
	result := make([]Response, 0, len(items))
	for _, item := range items {
		result = append(result, NewResponse(item, includeCorrectAnswers))
	}

	return result
}

func NewOptionListResponse(items []AnswerOption, includeCorrectAnswers bool) []OptionResponse {
	result := make([]OptionResponse, 0, len(items))
	for _, item := range items {
		var isCorrect *bool
		if includeCorrectAnswers {
			value := item.IsCorrect
			isCorrect = &value
		}

		result = append(result, OptionResponse{
			ID:         item.ID,
			QuestionID: item.QuestionID,
			Text:       item.Text,
			IsCorrect:  isCorrect,
			Position:   item.Position,
		})
	}

	return result
}
