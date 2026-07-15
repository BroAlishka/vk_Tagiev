package question

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"quiz-backend/internal/domain/quiz"
)

var (
	ErrForbidden               = errors.New("forbidden")
	ErrInvalidText             = errors.New("text must not be empty")
	ErrInvalidType             = errors.New("invalid question type")
	ErrInvalidPosition         = errors.New("position must be greater than or equal to 1")
	ErrInvalidPoints           = errors.New("points must be greater than or equal to 1")
	ErrInvalidTimeLimit        = errors.New("time_limit_seconds must be null or between 5 and 300")
	ErrInvalidOptionsCount     = errors.New("options count must be between 2 and 8")
	ErrInvalidOptionText       = errors.New("option text must not be empty")
	ErrInvalidOptionPosition   = errors.New("option position must be greater than or equal to 1")
	ErrDuplicateOptionPosition = errors.New("option positions must be unique")
	ErrInvalidCorrectOptions   = errors.New("invalid correct options count")
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, quizID, organizerID uuid.UUID, req CreateRequest) (*Question, error) {
	access, err := s.repo.GetQuizAccess(ctx, quizID)
	if err != nil {
		return nil, err
	}

	if access.OrganizerID != organizerID {
		return nil, ErrForbidden
	}

	item, err := buildQuestionFromCreateRequest(quizID, req)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Create(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *Service) ListByQuiz(ctx context.Context, quizID, currentUserID uuid.UUID, currentUserRole string) ([]*Question, bool, error) {
	access, err := s.repo.GetQuizAccess(ctx, quizID)
	if err != nil {
		return nil, false, err
	}

	includeCorrectAnswers, err := authorizeRead(access, currentUserID, currentUserRole)
	if err != nil {
		return nil, false, err
	}

	items, err := s.repo.ListByQuizID(ctx, quizID)
	if err != nil {
		return nil, false, err
	}

	return items, includeCorrectAnswers, nil
}

func (s *Service) Get(ctx context.Context, id, currentUserID uuid.UUID, currentUserRole string) (*Question, bool, error) {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, false, err
	}

	access, err := s.repo.GetQuizAccess(ctx, item.QuizID)
	if err != nil {
		return nil, false, err
	}

	includeCorrectAnswers, err := authorizeRead(access, currentUserID, currentUserRole)
	if err != nil {
		return nil, false, err
	}

	return item, includeCorrectAnswers, nil
}

func (s *Service) Update(ctx context.Context, id, organizerID uuid.UUID, req UpdateRequest) (*Question, error) {
	item, err := s.getOwned(ctx, id, organizerID)
	if err != nil {
		return nil, err
	}

	if err := applyUpdateRequest(item, req); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, item, req.Options.Set); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *Service) Delete(ctx context.Context, id, organizerID uuid.UUID) error {
	_, err := s.getOwned(ctx, id, organizerID)
	if err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) getOwned(ctx context.Context, id, organizerID uuid.UUID) (*Question, error) {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	access, err := s.repo.GetQuizAccess(ctx, item.QuizID)
	if err != nil {
		return nil, err
	}
	if access.OrganizerID != organizerID {
		return nil, ErrForbidden
	}
	return item, nil
}

func authorizeRead(access *QuizAccess, currentUserID uuid.UUID, currentUserRole string) (bool, error) {
	isOwner := currentUserRole == "organizer" && access.OrganizerID == currentUserID
	if access.Status == quiz.StatusPublished {
		return isOwner, nil
	}

	if isOwner {
		return true, nil
	}

	return false, ErrForbidden
}

func buildQuestionFromCreateRequest(quizID uuid.UUID, req CreateRequest) (*Question, error) {
	item := &Question{
		QuizID:           quizID,
		CategoryID:       req.CategoryID,
		Text:             strings.TrimSpace(req.Text),
		ImageURL:         normalizeOptionalString(req.ImageURL),
		Type:             Type(strings.TrimSpace(req.Type)),
		TimeLimitSeconds: req.TimeLimitSeconds,
		Position:         req.Position,
		Points:           req.Points,
	}

	item.Options = buildOptions(req.Options)

	if err := validateQuestion(item); err != nil {
		return nil, err
	}

	return item, nil
}

func applyUpdateRequest(item *Question, req UpdateRequest) error {
	if req.CategoryID.Set {
		item.CategoryID = req.CategoryID.Value
	}

	if req.Text.Set {
		if req.Text.Value == nil {
			return ErrInvalidText
		}
		item.Text = strings.TrimSpace(*req.Text.Value)
	}

	if req.ImageURL.Set {
		item.ImageURL = normalizeOptionalString(req.ImageURL.Value)
	}

	if req.Type.Set {
		if req.Type.Value == nil {
			return ErrInvalidType
		}
		item.Type = Type(strings.TrimSpace(*req.Type.Value))
	}

	if req.TimeLimitSeconds.Set {
		item.TimeLimitSeconds = req.TimeLimitSeconds.Value
	}

	if req.Position.Set {
		if req.Position.Value == nil {
			return ErrInvalidPosition
		}
		item.Position = *req.Position.Value
	}

	if req.Points.Set {
		if req.Points.Value == nil {
			return ErrInvalidPoints
		}
		item.Points = *req.Points.Value
	}

	if req.Options.Set {
		var requestOptions []AnswerOptionRequest
		if req.Options.Value != nil {
			requestOptions = *req.Options.Value
		}
		item.Options = buildOptions(requestOptions)
	}

	return validateQuestion(item)
}

func validateQuestion(item *Question) error {
	if strings.TrimSpace(item.Text) == "" {
		return ErrInvalidText
	}

	if !IsValidType(item.Type) {
		return ErrInvalidType
	}

	if item.Position < 1 {
		return ErrInvalidPosition
	}

	if item.Points < 1 {
		return ErrInvalidPoints
	}

	if item.TimeLimitSeconds != nil && (*item.TimeLimitSeconds < 5 || *item.TimeLimitSeconds > 300) {
		return ErrInvalidTimeLimit
	}

	return validateOptions(item.Options, item.Type)
}

func buildOptions(reqOptions []AnswerOptionRequest) []AnswerOption {
	options := make([]AnswerOption, 0, len(reqOptions))
	for _, reqOption := range reqOptions {
		options = append(options, AnswerOption{
			Text:      strings.TrimSpace(reqOption.Text),
			IsCorrect: reqOption.IsCorrect,
			Position:  reqOption.Position,
		})
	}

	return options
}

func validateOptions(options []AnswerOption, questionType Type) error {
	if len(options) < 2 || len(options) > 8 {
		return ErrInvalidOptionsCount
	}

	positions := make(map[int]struct{}, len(options))
	correctCount := 0
	for _, option := range options {
		if strings.TrimSpace(option.Text) == "" {
			return ErrInvalidOptionText
		}

		if option.Position < 1 {
			return ErrInvalidOptionPosition
		}

		if _, ok := positions[option.Position]; ok {
			return ErrDuplicateOptionPosition
		}
		positions[option.Position] = struct{}{}

		if option.IsCorrect {
			correctCount++
		}
	}

	switch questionType {
	case TypeSingle:
		if correctCount != 1 {
			return ErrInvalidCorrectOptions
		}
	case TypeMultiple:
		if correctCount < 1 {
			return ErrInvalidCorrectOptions
		}
	default:
		return ErrInvalidType
	}

	return nil
}

func normalizeOptionalString(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}
