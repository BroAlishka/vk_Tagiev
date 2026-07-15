package ws

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHubBroadcastsOnlyToRequestedRoom(t *testing.T) {
	hub := NewHub()
	roomID := uuid.New()
	otherRoomID := uuid.New()
	client := NewClient(hub, nil, uuid.New(), "participant", roomID)
	otherClient := NewClient(hub, nil, uuid.New(), "participant", otherRoomID)
	hub.Register(client)
	hub.Register(otherClient)
	t.Cleanup(func() {
		hub.Unregister(client)
		hub.Unregister(otherClient)
	})

	hub.Broadcast(roomID, Event{
		Type: EventQuestionFinished,
		Payload: QuestionFinishedPayload{
			RoomID:            roomID,
			QuestionSessionID: uuid.New(),
		},
	})

	select {
	case message := <-client.send:
		var event Event
		if err := json.Unmarshal(message, &event); err != nil {
			t.Fatalf("unmarshal event: %v", err)
		}
		if event.Type != EventQuestionFinished {
			t.Fatalf("event type = %q, want %q", event.Type, EventQuestionFinished)
		}
	case <-time.After(time.Second):
		t.Fatal("room client did not receive event")
	}

	select {
	case message := <-otherClient.send:
		t.Fatalf("other room received event: %s", message)
	default:
	}
}

func TestHubRemovesClientWhenSendQueueIsFull(t *testing.T) {
	hub := NewHub()
	roomID := uuid.New()
	client := NewClient(hub, nil, uuid.New(), "participant", roomID)
	hub.Register(client)

	for i := 0; i < cap(client.send); i++ {
		client.send <- []byte("queued")
	}
	hub.Broadcast(roomID, Event{Type: EventLeaderboardUpdated, Payload: struct{}{}})

	if got := hub.ConnectionCount(roomID); got != 0 {
		t.Fatalf("connection count = %d, want 0", got)
	}
}

func TestLiveQuestionJSONDoesNotExposeCorrectness(t *testing.T) {
	event := Event{
		Type: EventQuestionStarted,
		Payload: QuestionStartedPayload{
			RoomID:            uuid.New(),
			QuestionSessionID: uuid.New(),
			Question: LiveQuestion{
				ID:      uuid.New(),
				Text:    "2 + 2?",
				Type:    "single",
				Options: []LiveOption{{ID: uuid.New(), Text: "4", Position: 1}},
			},
		},
	}

	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}
	if strings.Contains(string(payload), "is_correct") {
		t.Fatalf("live event exposes correctness: %s", payload)
	}
}
