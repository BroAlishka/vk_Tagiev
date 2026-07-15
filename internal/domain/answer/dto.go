package answer

import (
	"time"

	"github.com/google/uuid"
)

type SubmitRequest struct {
	QuestionSessionID uuid.UUID   `json:"question_session_id" binding:"required"`
	SelectedOptionIDs []uuid.UUID `json:"selected_option_ids" binding:"required"`
}

type SubmitResponse struct {
	ID                uuid.UUID `json:"id"`
	RoomID            uuid.UUID `json:"room_id"`
	QuestionSessionID uuid.UUID `json:"question_session_id"`
	QuestionID        uuid.UUID `json:"question_id"`
	IsCorrect         bool      `json:"is_correct"`
	PointsAwarded     int       `json:"points_awarded"`
	AnsweredAt        time.Time `json:"answered_at"`
}

type MyAnswerResponse struct {
	QuestionSessionID uuid.UUID   `json:"question_session_id"`
	SelectedOptionIDs []uuid.UUID `json:"selected_option_ids"`
	IsCorrect         bool        `json:"is_correct"`
	PointsAwarded     int         `json:"points_awarded"`
	AnsweredAt        time.Time   `json:"answered_at"`
}

func NewSubmitResponse(item *ParticipantAnswer) SubmitResponse {
	return SubmitResponse{
		ID:                item.ID,
		RoomID:            item.RoomID,
		QuestionSessionID: item.QuestionSessionID,
		QuestionID:        item.QuestionID,
		IsCorrect:         item.IsCorrect,
		PointsAwarded:     item.PointsAwarded,
		AnsweredAt:        item.AnsweredAt,
	}
}

func NewMyAnswerResponse(item *ParticipantAnswer) MyAnswerResponse {
	return MyAnswerResponse{
		QuestionSessionID: item.QuestionSessionID,
		SelectedOptionIDs: item.SelectedOptionIDs,
		IsCorrect:         item.IsCorrect,
		PointsAwarded:     item.PointsAwarded,
		AnsweredAt:        item.AnsweredAt,
	}
}
