package answer

import (
	"time"

	"github.com/google/uuid"
)

type ParticipantAnswer struct {
	ID                uuid.UUID
	RoomID            uuid.UUID
	QuestionSessionID uuid.UUID
	QuestionID        uuid.UUID
	UserID            uuid.UUID
	SelectedOptionIDs []uuid.UUID
	IsCorrect         bool
	PointsAwarded     int
	AnsweredAt        time.Time
}

type LeaderboardEntry struct {
	UserID      uuid.UUID `json:"user_id"`
	DisplayName string    `json:"display_name"`
	Points      int       `json:"points"`
}

type RoomAccess struct {
	OrganizerID uuid.UUID
	Joined      bool
}
