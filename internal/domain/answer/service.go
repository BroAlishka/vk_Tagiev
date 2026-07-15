package answer

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

var (
	ErrRoomNotFound             = errors.New("room not found")
	ErrQuestionSessionNotFound  = errors.New("question session not found")
	ErrInvalidQuestionSessionID = errors.New("invalid question_session_id")
	ErrAnswerNotFound           = errors.New("answer not found")
	ErrForbidden                = errors.New("forbidden")
	ErrRoomNotActive            = errors.New("room is not active")
	ErrQuestionSessionNotActive = errors.New("question session is not active")
	ErrQuestionMismatch         = errors.New("question session does not match current question")
	ErrQuestionExpired          = errors.New("question time expired")
	ErrAlreadyAnswered          = errors.New("question already answered")
	ErrNoSelectedOptions        = errors.New("selected_option_ids must not be empty")
	ErrDuplicateOptions         = errors.New("selected_option_ids must be unique")
	ErrInvalidSelectedOptions   = errors.New("selected options must belong to current question")
	ErrInvalidSingleSelection   = errors.New("single question requires exactly one selected option")
)

type Repository interface {
	Submit(ctx context.Context, roomID, userID, questionSessionID uuid.UUID, selectedOptionIDs []uuid.UUID) (*ParticipantAnswer, error)
	GetRoomAccess(ctx context.Context, roomID, userID uuid.UUID) (*RoomAccess, error)
	ListLeaderboard(ctx context.Context, roomID uuid.UUID) ([]LeaderboardEntry, error)
	GetMyAnswer(ctx context.Context, roomID, userID, questionSessionID uuid.UUID) (*ParticipantAnswer, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Submit(ctx context.Context, roomID, userID uuid.UUID, req SubmitRequest) (*ParticipantAnswer, error) {
	if req.QuestionSessionID == uuid.Nil {
		return nil, ErrInvalidQuestionSessionID
	}
	if len(req.SelectedOptionIDs) == 0 {
		return nil, ErrNoSelectedOptions
	}
	if hasDuplicateUUIDs(req.SelectedOptionIDs) {
		return nil, ErrDuplicateOptions
	}
	return s.repo.Submit(ctx, roomID, userID, req.QuestionSessionID, req.SelectedOptionIDs)
}

func (s *Service) Leaderboard(ctx context.Context, roomID, userID uuid.UUID, role string) ([]LeaderboardEntry, error) {
	access, err := s.repo.GetRoomAccess(ctx, roomID, userID)
	if err != nil {
		return nil, err
	}
	if role == "organizer" {
		if access.OrganizerID != userID {
			return nil, ErrForbidden
		}
	} else if role == "participant" {
		if !access.Joined {
			return nil, ErrForbidden
		}
	} else {
		return nil, ErrForbidden
	}
	return s.repo.ListLeaderboard(ctx, roomID)
}

func (s *Service) GetMyAnswer(ctx context.Context, roomID, userID, questionSessionID uuid.UUID) (*ParticipantAnswer, error) {
	access, err := s.repo.GetRoomAccess(ctx, roomID, userID)
	if err != nil {
		return nil, err
	}
	if !access.Joined {
		return nil, ErrForbidden
	}
	return s.repo.GetMyAnswer(ctx, roomID, userID, questionSessionID)
}

func hasDuplicateUUIDs(ids []uuid.UUID) bool {
	seen := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if _, exists := seen[id]; exists {
			return true
		}
		seen[id] = struct{}{}
	}
	return false
}

func isCorrectSelection(selected, correct map[uuid.UUID]struct{}) bool {
	if len(selected) != len(correct) {
		return false
	}
	for id := range selected {
		if _, exists := correct[id]; !exists {
			return false
		}
	}
	return true
}
