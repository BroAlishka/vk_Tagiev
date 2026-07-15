package room

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"quiz-backend/internal/domain/question"
)

func TestCurrentQuestionResponseDoesNotExposeCorrectAnswers(t *testing.T) {
	startedAt := time.Now()
	item := &CurrentQuestion{
		SessionID: uuid.New(),
		RoomID:    uuid.New(),
		StartedAt: startedAt,
		EndsAt:    startedAt.Add(30 * time.Second),
		Question: question.Question{
			ID:       uuid.New(),
			Text:     "Question",
			Type:     question.TypeSingle,
			Position: 1,
			Points:   1,
			Options: []question.AnswerOption{
				{ID: uuid.New(), Text: "Correct", IsCorrect: true, Position: 1},
			},
		},
	}

	payload, err := json.Marshal(NewCurrentQuestionResponse(item))
	if err != nil {
		t.Fatalf("marshal current question response: %v", err)
	}
	if strings.Contains(string(payload), "is_correct") {
		t.Fatalf("live response exposes is_correct: %s", payload)
	}
}
