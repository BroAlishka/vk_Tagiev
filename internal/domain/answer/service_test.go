package answer

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type answerRepoStub struct {
	access      *RoomAccess
	accessErr   error
	submitCalls int
	listed      bool
	answer      *ParticipantAnswer
}

func (r *answerRepoStub) Submit(_ context.Context, roomID, userID, sessionID uuid.UUID, optionIDs []uuid.UUID) (*ParticipantAnswer, error) {
	r.submitCalls++
	return &ParticipantAnswer{
		RoomID: roomID, UserID: userID, QuestionSessionID: sessionID, SelectedOptionIDs: optionIDs,
	}, nil
}

func (r *answerRepoStub) GetRoomAccess(context.Context, uuid.UUID, uuid.UUID) (*RoomAccess, error) {
	return r.access, r.accessErr
}

func (r *answerRepoStub) ListLeaderboard(context.Context, uuid.UUID) ([]LeaderboardEntry, error) {
	r.listed = true
	return []LeaderboardEntry{{DisplayName: "Player", Points: 1}}, nil
}

func (r *answerRepoStub) GetMyAnswer(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (*ParticipantAnswer, error) {
	if r.answer == nil {
		return nil, ErrAnswerNotFound
	}
	return r.answer, nil
}

func TestIsCorrectSelectionRequiresExactSet(t *testing.T) {
	a := uuid.New()
	b := uuid.New()
	c := uuid.New()

	tests := []struct {
		name     string
		selected []uuid.UUID
		correct  []uuid.UUID
		want     bool
	}{
		{"single correct", []uuid.UUID{a}, []uuid.UUID{a}, true},
		{"single wrong", []uuid.UUID{b}, []uuid.UUID{a}, false},
		{"multiple exact", []uuid.UUID{b, a}, []uuid.UUID{a, b}, true},
		{"multiple missing", []uuid.UUID{a}, []uuid.UUID{a, b}, false},
		{"multiple extra", []uuid.UUID{a, b, c}, []uuid.UUID{a, b}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isCorrectSelection(uuidSet(tt.selected), uuidSet(tt.correct)); got != tt.want {
				t.Fatalf("isCorrectSelection() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSubmitRejectsInvalidOptionListsBeforeRepository(t *testing.T) {
	sessionID := uuid.New()
	optionID := uuid.New()
	tests := []struct {
		name string
		req  SubmitRequest
		err  error
	}{
		{"missing session", SubmitRequest{SelectedOptionIDs: []uuid.UUID{optionID}}, ErrInvalidQuestionSessionID},
		{"empty selection", SubmitRequest{QuestionSessionID: sessionID}, ErrNoSelectedOptions},
		{"duplicate selection", SubmitRequest{QuestionSessionID: sessionID, SelectedOptionIDs: []uuid.UUID{optionID, optionID}}, ErrDuplicateOptions},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &answerRepoStub{}
			_, err := NewService(repo).Submit(context.Background(), uuid.New(), uuid.New(), tt.req)
			if !errors.Is(err, tt.err) {
				t.Fatalf("Submit() error = %v, want %v", err, tt.err)
			}
			if repo.submitCalls != 0 {
				t.Fatal("repository was called for invalid request")
			}
		})
	}
}

func TestLeaderboardAccess(t *testing.T) {
	ownerID := uuid.New()
	participantID := uuid.New()
	roomID := uuid.New()

	tests := []struct {
		name   string
		userID uuid.UUID
		role   string
		access *RoomAccess
		want   error
	}{
		{"owner", ownerID, "organizer", &RoomAccess{OrganizerID: ownerID}, nil},
		{"other organizer", uuid.New(), "organizer", &RoomAccess{OrganizerID: ownerID}, ErrForbidden},
		{"joined participant", participantID, "participant", &RoomAccess{OrganizerID: ownerID, Joined: true}, nil},
		{"not joined participant", participantID, "participant", &RoomAccess{OrganizerID: ownerID}, ErrForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &answerRepoStub{access: tt.access}
			_, err := NewService(repo).Leaderboard(context.Background(), roomID, tt.userID, tt.role)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Leaderboard() error = %v, want %v", err, tt.want)
			}
			if repo.listed != (tt.want == nil) {
				t.Fatalf("repository listed = %v, want %v", repo.listed, tt.want == nil)
			}
		})
	}
}

func uuidSet(ids []uuid.UUID) map[uuid.UUID]struct{} {
	result := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		result[id] = struct{}{}
	}
	return result
}
