package question

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"quiz-backend/internal/domain/quiz"
)

func validQuestion() *Question {
	limit := 30
	return &Question{
		Text: "Question", Type: TypeSingle, TimeLimitSeconds: &limit, Position: 1, Points: 1,
		Options: []AnswerOption{
			{Text: "Correct", IsCorrect: true, Position: 1},
			{Text: "Wrong", Position: 2},
		},
	}
}

func TestQuestionValidation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Question)
		err    error
	}{
		{"blank text", func(q *Question) { q.Text = "  " }, ErrInvalidText},
		{"invalid type", func(q *Question) { q.Type = "text" }, ErrInvalidType},
		{"invalid position", func(q *Question) { q.Position = 0 }, ErrInvalidPosition},
		{"invalid points", func(q *Question) { q.Points = 0 }, ErrInvalidPoints},
		{"too few options", func(q *Question) { q.Options = q.Options[:1] }, ErrInvalidOptionsCount},
		{"blank option", func(q *Question) { q.Options[0].Text = " " }, ErrInvalidOptionText},
		{"duplicate position", func(q *Question) { q.Options[1].Position = 1 }, ErrDuplicateOptionPosition},
		{"single with two correct", func(q *Question) { q.Options[1].IsCorrect = true }, ErrInvalidCorrectOptions},
		{"multiple without correct", func(q *Question) {
			q.Type = TypeMultiple
			q.Options[0].IsCorrect = false
		}, ErrInvalidCorrectOptions},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := validQuestion()
			tt.mutate(item)
			if err := validateQuestion(item); !errors.Is(err, tt.err) {
				t.Fatalf("validateQuestion() error = %v, want %v", err, tt.err)
			}
		})
	}
}

func TestQuestionReadAccessAndCorrectAnswerVisibility(t *testing.T) {
	ownerID := uuid.New()
	access := &QuizAccess{OrganizerID: ownerID, Status: quiz.StatusPublished}

	includeCorrect, err := authorizeRead(access, ownerID, "organizer")
	if err != nil || !includeCorrect {
		t.Fatalf("owner access = (%v, %v), want (true, nil)", includeCorrect, err)
	}
	includeCorrect, err = authorizeRead(access, uuid.New(), "organizer")
	if err != nil || includeCorrect {
		t.Fatalf("other organizer access = (%v, %v), want (false, nil)", includeCorrect, err)
	}
	includeCorrect, err = authorizeRead(access, uuid.New(), "participant")
	if err != nil || includeCorrect {
		t.Fatalf("participant access = (%v, %v), want (false, nil)", includeCorrect, err)
	}

	payload, err := json.Marshal(NewResponse(validQuestion(), false))
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	if strings.Contains(string(payload), "is_correct") {
		t.Fatalf("public question response exposes is_correct: %s", payload)
	}

	access.Status = quiz.StatusDraft
	if _, err := authorizeRead(access, uuid.New(), "participant"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("draft participant error = %v, want %v", err, ErrForbidden)
	}
}
