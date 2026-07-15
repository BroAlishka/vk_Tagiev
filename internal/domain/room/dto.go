package room

import (
	"time"

	"github.com/google/uuid"

	"quiz-backend/internal/domain/question"
)

type JoinRequest struct {
	Code        string `json:"code" binding:"required"`
	DisplayName string `json:"display_name" binding:"required"`
}

type RoomResponse struct {
	ID                uuid.UUID  `json:"id"`
	QuizID            uuid.UUID  `json:"quiz_id"`
	OrganizerID       uuid.UUID  `json:"organizer_id"`
	Code              string     `json:"code"`
	Status            Status     `json:"status"`
	CurrentQuestionID *uuid.UUID `json:"current_question_id"`
	PlayersCount      *int       `json:"players_count,omitempty"`
	StartedAt         *time.Time `json:"started_at"`
	FinishedAt        *time.Time `json:"finished_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type JoinResponse struct {
	Room   RoomJoinResponse `json:"room"`
	Player PlayerResponse   `json:"player"`
}

type RoomJoinResponse struct {
	ID     uuid.UUID `json:"id"`
	QuizID uuid.UUID `json:"quiz_id"`
	Code   string    `json:"code"`
	Status Status    `json:"status"`
}

type PlayerResponse struct {
	ID          uuid.UUID `json:"id"`
	RoomID      uuid.UUID `json:"room_id,omitempty"`
	UserID      uuid.UUID `json:"user_id"`
	DisplayName string    `json:"display_name"`
	JoinedAt    time.Time `json:"joined_at"`
}

type HistoryResponse struct {
	ID           uuid.UUID  `json:"id"`
	QuizID       uuid.UUID  `json:"quiz_id"`
	QuizTitle    string     `json:"quiz_title"`
	Code         string     `json:"code"`
	Status       Status     `json:"status"`
	PlayersCount int        `json:"players_count"`
	MyPoints     *int       `json:"my_points,omitempty"`
	StartedAt    *time.Time `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

type CancelResponse struct {
	ID     uuid.UUID `json:"id"`
	Status Status    `json:"status"`
}

type LiveRoomResponse struct {
	ID                uuid.UUID  `json:"id"`
	Status            Status     `json:"status"`
	CurrentQuestionID *uuid.UUID `json:"current_question_id"`
	FinishedAt        *time.Time `json:"finished_at,omitempty"`
}

type RoomControlResponse struct {
	Room            LiveRoomResponse `json:"room"`
	QuestionSession *QuestionSession `json:"question_session,omitempty"`
}

type LiveOptionResponse struct {
	ID       uuid.UUID `json:"id"`
	Text     string    `json:"text"`
	Position int       `json:"position"`
}

type LiveQuestionResponse struct {
	ID               uuid.UUID            `json:"id"`
	Text             string               `json:"text"`
	ImageURL         *string              `json:"image_url"`
	Type             question.Type        `json:"type"`
	TimeLimitSeconds *int                 `json:"time_limit_seconds"`
	Position         int                  `json:"position"`
	Points           int                  `json:"points"`
	Options          []LiveOptionResponse `json:"options"`
}

type CurrentQuestionResponse struct {
	QuestionSessionID uuid.UUID            `json:"question_session_id"`
	RoomID            uuid.UUID            `json:"room_id"`
	Question          LiveQuestionResponse `json:"question"`
	StartedAt         time.Time            `json:"started_at"`
	EndsAt            time.Time            `json:"ends_at"`
}

func NewRoomResponse(item *Room, includePlayersCount bool) RoomResponse {
	var playersCount *int
	if includePlayersCount {
		value := item.PlayersCount
		playersCount = &value
	}

	return RoomResponse{
		ID:                item.ID,
		QuizID:            item.QuizID,
		OrganizerID:       item.OrganizerID,
		Code:              item.Code,
		Status:            item.Status,
		CurrentQuestionID: item.CurrentQuestionID,
		PlayersCount:      playersCount,
		StartedAt:         item.StartedAt,
		FinishedAt:        item.FinishedAt,
		CreatedAt:         item.CreatedAt,
		UpdatedAt:         item.UpdatedAt,
	}
}

func NewRoomJoinResponse(item *Room) RoomJoinResponse {
	return RoomJoinResponse{
		ID:     item.ID,
		QuizID: item.QuizID,
		Code:   item.Code,
		Status: item.Status,
	}
}

func NewPlayerResponse(item *Player, includeRoomID bool) PlayerResponse {
	response := PlayerResponse{
		ID:          item.ID,
		UserID:      item.UserID,
		DisplayName: item.DisplayName,
		JoinedAt:    item.JoinedAt,
	}
	if includeRoomID {
		response.RoomID = item.RoomID
	}

	return response
}

func NewPlayerListResponse(items []*Player) []PlayerResponse {
	result := make([]PlayerResponse, 0, len(items))
	for _, item := range items {
		result = append(result, NewPlayerResponse(item, false))
	}

	return result
}

func NewHistoryResponse(items []*HistoryItem) []HistoryResponse {
	result := make([]HistoryResponse, 0, len(items))
	for _, item := range items {
		result = append(result, HistoryResponse{
			ID:           item.ID,
			QuizID:       item.QuizID,
			QuizTitle:    item.QuizTitle,
			Code:         item.Code,
			Status:       item.Status,
			PlayersCount: item.PlayersCount,
			MyPoints:     item.MyPoints,
			StartedAt:    item.StartedAt,
			FinishedAt:   item.FinishedAt,
			CreatedAt:    item.CreatedAt,
		})
	}
	return result
}

func NewCancelResponse(item *Room) CancelResponse {
	return CancelResponse{
		ID:     item.ID,
		Status: item.Status,
	}
}

func NewRoomControlResponse(item *Room, session *QuestionSession) RoomControlResponse {
	response := RoomControlResponse{
		Room: LiveRoomResponse{
			ID:                item.ID,
			Status:            item.Status,
			CurrentQuestionID: item.CurrentQuestionID,
			FinishedAt:        item.FinishedAt,
		},
	}
	if session != nil {
		response.QuestionSession = session
	}

	return response
}

func NewCurrentQuestionResponse(item *CurrentQuestion) CurrentQuestionResponse {
	options := make([]LiveOptionResponse, 0, len(item.Question.Options))
	for _, option := range item.Question.Options {
		options = append(options, LiveOptionResponse{
			ID:       option.ID,
			Text:     option.Text,
			Position: option.Position,
		})
	}

	return CurrentQuestionResponse{
		QuestionSessionID: item.SessionID,
		RoomID:            item.RoomID,
		Question: LiveQuestionResponse{
			ID:               item.Question.ID,
			Text:             item.Question.Text,
			ImageURL:         item.Question.ImageURL,
			Type:             item.Question.Type,
			TimeLimitSeconds: item.Question.TimeLimitSeconds,
			Position:         item.Question.Position,
			Points:           item.Question.Points,
			Options:          options,
		},
		StartedAt: item.StartedAt,
		EndsAt:    item.EndsAt,
	}
}
