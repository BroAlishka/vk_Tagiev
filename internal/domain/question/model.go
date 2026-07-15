package question

import (
	"time"

	"github.com/google/uuid"

	"quiz-backend/internal/domain/category"
	"quiz-backend/internal/domain/quiz"
)

type Type string

const (
	TypeSingle   Type = "single"
	TypeMultiple Type = "multiple"
)

func IsValidType(questionType Type) bool {
	return questionType == TypeSingle || questionType == TypeMultiple
}

type Question struct {
	ID               uuid.UUID
	QuizID           uuid.UUID
	CategoryID       *uuid.UUID
	Category         *category.Category
	Text             string
	ImageURL         *string
	Type             Type
	TimeLimitSeconds *int
	Position         int
	Points           int
	Options          []AnswerOption
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type AnswerOption struct {
	ID         uuid.UUID
	QuestionID uuid.UUID
	Text       string
	IsCorrect  bool
	Position   int
}

type QuizAccess struct {
	OrganizerID uuid.UUID
	Status      quiz.Status
}
