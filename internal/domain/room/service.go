package room

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"strings"

	"github.com/google/uuid"

	"quiz-backend/internal/domain/quiz"
)

const (
	codeLength       = 6
	codeAlphabet     = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	maxCodeAttempts  = 10
	maxDisplayLength = 40
)

var (
	ErrForbidden             = errors.New("forbidden")
	ErrQuizNotPublished      = errors.New("quiz must be published")
	ErrQuizHasNoQuestions    = errors.New("quiz must have at least one question")
	ErrInvalidDisplayName    = errors.New("display_name length must be between 1 and 40")
	ErrRoomNotJoinable       = errors.New("room is not waiting")
	ErrRoomCannotBeCancelled = errors.New("only waiting room can be cancelled")
	ErrRoomCannotBeStarted   = errors.New("only waiting room can be started")
	ErrRoomHasNoParticipants = errors.New("room must have at least one participant")
	ErrRoomNotActive         = errors.New("room is not active")
	ErrNoActiveQuestion      = errors.New("no active question")
	ErrCodeGenerationFailed  = errors.New("failed to generate unique room code")
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, quizID, organizerID uuid.UUID) (*Room, error) {
	quizInfo, err := s.repo.GetQuizInfo(ctx, quizID)
	if err != nil {
		return nil, err
	}

	if quizInfo.OrganizerID != organizerID {
		return nil, ErrForbidden
	}

	if quizInfo.Status != quiz.StatusPublished {
		return nil, ErrQuizNotPublished
	}

	if quizInfo.QuestionsCount < 1 {
		return nil, ErrQuizHasNoQuestions
	}

	for attempt := 0; attempt < maxCodeAttempts; attempt++ {
		code, err := generateCode()
		if err != nil {
			return nil, err
		}

		item := &Room{
			QuizID:      quizID,
			OrganizerID: organizerID,
			Code:        code,
		}

		err = s.repo.Create(ctx, item)
		if err == nil {
			return item, nil
		}

		if !errors.Is(err, ErrCodeAlreadyExists) {
			return nil, err
		}
	}

	return nil, ErrCodeGenerationFailed
}

func (s *Service) Get(ctx context.Context, id, userID uuid.UUID) (*Room, error) {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := s.ensureRoomVisible(ctx, item, userID); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *Service) ListHistory(ctx context.Context, userID uuid.UUID, role string) ([]*HistoryItem, error) {
	if role != "organizer" && role != "participant" {
		return nil, ErrForbidden
	}
	return s.repo.ListHistory(ctx, userID, role)
}

func (s *Service) Join(ctx context.Context, code string, displayName string, userID uuid.UUID) (*Room, *Player, bool, error) {
	normalizedCode := strings.ToUpper(strings.TrimSpace(code))
	normalizedDisplayName := strings.TrimSpace(displayName)
	if len([]rune(normalizedDisplayName)) < 1 || len([]rune(normalizedDisplayName)) > maxDisplayLength {
		return nil, nil, false, ErrInvalidDisplayName
	}

	item, player, created, err := s.repo.JoinByCode(ctx, normalizedCode, userID, normalizedDisplayName)
	if err != nil {
		return nil, nil, false, err
	}

	return item, player, created, nil
}

func (s *Service) ListPlayers(ctx context.Context, roomID, userID uuid.UUID) ([]*Player, error) {
	item, err := s.repo.GetByID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	if err := s.ensureRoomVisible(ctx, item, userID); err != nil {
		return nil, err
	}

	return s.repo.ListPlayers(ctx, roomID)
}

func (s *Service) Cancel(ctx context.Context, id, organizerID uuid.UUID) (*Room, error) {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if item.OrganizerID != organizerID {
		return nil, ErrForbidden
	}

	if item.Status != StatusWaiting {
		return nil, ErrRoomCannotBeCancelled
	}

	if err := s.repo.Cancel(ctx, id); err != nil {
		return nil, err
	}
	item.Status = StatusCancelled
	return item, nil
}

func (s *Service) Start(ctx context.Context, id, organizerID uuid.UUID) (*Room, *QuestionSession, error) {
	return s.repo.Start(ctx, id, organizerID)
}

func (s *Service) NextQuestion(ctx context.Context, id, organizerID uuid.UUID) (*Room, *QuestionSession, *uuid.UUID, error) {
	return s.repo.NextQuestion(ctx, id, organizerID)
}

func (s *Service) Finish(ctx context.Context, id, organizerID uuid.UUID) (*Room, *uuid.UUID, error) {
	return s.repo.Finish(ctx, id, organizerID)
}

func (s *Service) GetCurrentQuestion(ctx context.Context, id, userID uuid.UUID, role string) (*CurrentQuestion, error) {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	allowed, err := s.hasAccess(ctx, item, userID, role)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrForbidden
	}
	return s.repo.GetCurrentQuestion(ctx, id)
}

func (s *Service) CanAccessRoom(ctx context.Context, id, userID uuid.UUID, role string) (bool, error) {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		return false, err
	}

	return s.hasAccess(ctx, item, userID, role)
}

func (s *Service) ensureRoomVisible(ctx context.Context, item *Room, userID uuid.UUID) error {
	allowed, err := s.hasAccess(ctx, item, userID, "")
	if err != nil {
		return err
	}
	if !allowed {
		return ErrForbidden
	}
	return nil
}

func (s *Service) hasAccess(ctx context.Context, item *Room, userID uuid.UUID, role string) (bool, error) {
	if role == "organizer" || role == "" {
		if item.OrganizerID == userID {
			return true, nil
		}
		if role == "organizer" {
			return false, nil
		}
	}
	if role == "participant" || role == "" {
		return s.repo.IsPlayerInRoom(ctx, item.ID, userID)
	}
	return false, nil
}

func generateCode() (string, error) {
	var builder strings.Builder
	builder.Grow(codeLength)

	max := big.NewInt(int64(len(codeAlphabet)))
	for i := 0; i < codeLength; i++ {
		index, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}

		builder.WriteByte(codeAlphabet[index.Int64()])
	}

	return builder.String(), nil
}
