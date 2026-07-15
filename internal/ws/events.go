package ws

import (
	"time"

	"github.com/google/uuid"
)

const (
	EventParticipantJoined  = "participant_joined"
	EventQuizStarted        = "quiz_started"
	EventQuestionStarted    = "question_started"
	EventQuestionFinished   = "question_finished"
	EventLeaderboardUpdated = "leaderboard_updated"
	EventQuizFinished       = "quiz_finished"
)

type Event struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

type Player struct {
	UserID      uuid.UUID `json:"user_id"`
	DisplayName string    `json:"display_name"`
}

type ParticipantJoinedPayload struct {
	RoomID uuid.UUID `json:"room_id"`
	Player Player    `json:"player"`
}

type LiveOption struct {
	ID       uuid.UUID `json:"id"`
	Text     string    `json:"text"`
	Position int       `json:"position"`
}

type LiveQuestion struct {
	ID               uuid.UUID    `json:"id"`
	Text             string       `json:"text"`
	ImageURL         *string      `json:"image_url"`
	Type             string       `json:"type"`
	TimeLimitSeconds int          `json:"time_limit_seconds"`
	Position         int          `json:"position"`
	Points           int          `json:"points"`
	Options          []LiveOption `json:"options"`
}

type QuestionStartedPayload struct {
	RoomID            uuid.UUID    `json:"room_id"`
	QuestionSessionID uuid.UUID    `json:"question_session_id"`
	Question          LiveQuestion `json:"question"`
	StartedAt         time.Time    `json:"started_at"`
	EndsAt            time.Time    `json:"ends_at"`
}

type QuestionFinishedPayload struct {
	RoomID            uuid.UUID `json:"room_id"`
	QuestionSessionID uuid.UUID `json:"question_session_id"`
}

type LeaderboardEntry struct {
	UserID      uuid.UUID `json:"user_id"`
	DisplayName string    `json:"display_name"`
	Points      int       `json:"points"`
}

type LeaderboardPayload struct {
	RoomID      uuid.UUID          `json:"room_id"`
	Leaderboard []LeaderboardEntry `json:"leaderboard"`
}
