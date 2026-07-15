package room

import (
	"time"

	"github.com/google/uuid"

	"quiz-backend/internal/domain/question"
	"quiz-backend/internal/domain/quiz"
)

type Status string

const (
	StatusWaiting   Status = "waiting"
	StatusActive    Status = "active"
	StatusFinished  Status = "finished"
	StatusCancelled Status = "cancelled"
)

type Room struct {
	ID                uuid.UUID
	QuizID            uuid.UUID
	OrganizerID       uuid.UUID
	Code              string
	Status            Status
	CurrentQuestionID *uuid.UUID
	PlayersCount      int
	StartedAt         *time.Time
	FinishedAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type Player struct {
	ID          uuid.UUID
	RoomID      uuid.UUID
	UserID      uuid.UUID
	DisplayName string
	JoinedAt    time.Time
}

type HistoryItem struct {
	ID           uuid.UUID
	QuizID       uuid.UUID
	QuizTitle    string
	Code         string
	Status       Status
	PlayersCount int
	MyPoints     *int
	StartedAt    *time.Time
	FinishedAt   *time.Time
	CreatedAt    time.Time
}

type QuizInfo struct {
	OrganizerID    uuid.UUID
	Status         quiz.Status
	QuestionsCount int
}

type QuestionSessionStatus string

const (
	QuestionSessionActive   QuestionSessionStatus = "active"
	QuestionSessionFinished QuestionSessionStatus = "finished"
)

type QuestionSession struct {
	ID         uuid.UUID             `json:"id"`
	RoomID     uuid.UUID             `json:"room_id"`
	QuestionID uuid.UUID             `json:"question_id"`
	Status     QuestionSessionStatus `json:"status"`
	StartedAt  time.Time             `json:"started_at"`
}

type CurrentQuestion struct {
	SessionID uuid.UUID
	RoomID    uuid.UUID
	Question  question.Question
	StartedAt time.Time
	EndsAt    time.Time
}
