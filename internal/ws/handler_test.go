package ws

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	tokenjwt "quiz-backend/internal/pkg/jwt"
)

type tokenParserStub struct {
	claims *tokenjwt.Claims
	err    error
}

func (s tokenParserStub) Parse(string) (*tokenjwt.Claims, error) {
	return s.claims, s.err
}

type roomAuthorizerStub struct {
	allowed bool
	err     error
	roomID  uuid.UUID
	userID  uuid.UUID
	role    string
}

func (s *roomAuthorizerStub) CanAccessRoom(_ context.Context, roomID, userID uuid.UUID, role string) (bool, error) {
	s.roomID = roomID
	s.userID = userID
	s.role = role
	return s.allowed, s.err
}

func TestConnectRejectsMissingTokenBeforeUpgrade(t *testing.T) {
	router := websocketTestRouter(NewHandler(NewHub(), nil, nil))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/ws/rooms/"+uuid.NewString(), nil)

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

func TestWebsocketTokenSupportsQueryAndBearerHeader(t *testing.T) {
	tests := []struct {
		name   string
		target string
		header string
		want   string
	}{
		{name: "query", target: "/ws?token=query-token", header: "Bearer header-token", want: "query-token"},
		{name: "bearer header", target: "/ws", header: "Bearer header-token", want: "header-token"},
		{name: "missing", target: "/ws", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tt.target, nil)
			request.Header.Set("Authorization", tt.header)
			if got := websocketToken(request); got != tt.want {
				t.Fatalf("token = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCheckOriginAllowsFrontendAndSameHost(t *testing.T) {
	checker := checkOrigin("http://localhost:5173")
	tests := []struct {
		name   string
		origin string
		host   string
		want   bool
	}{
		{name: "configured frontend", origin: "http://localhost:5173", host: "localhost:8080", want: true},
		{name: "same host", origin: "http://localhost:8080", host: "localhost:8080", want: true},
		{name: "non browser client", host: "localhost:8080", want: true},
		{name: "unknown origin", origin: "https://example.com", host: "localhost:8080", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "http://"+tt.host+"/ws", nil)
			request.Header.Set("Origin", tt.origin)
			if got := checker(request); got != tt.want {
				t.Fatalf("allowed = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConnectRejectsInvalidTokenAndForbiddenUser(t *testing.T) {
	roomID := uuid.New()

	t.Run("invalid token", func(t *testing.T) {
		handler := NewHandler(NewHub(), tokenParserStub{err: errors.New("bad token")}, nil)
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/ws/rooms/"+roomID.String()+"?token=bad", nil)
		websocketTestRouter(handler).ServeHTTP(recorder, request)
		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
		}
	})

	t.Run("forbidden", func(t *testing.T) {
		claims := &tokenjwt.Claims{UserID: uuid.New(), Role: "participant"}
		handler := NewHandler(NewHub(), tokenParserStub{claims: claims}, &roomAuthorizerStub{})
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/ws/rooms/"+roomID.String()+"?token=valid", nil)
		websocketTestRouter(handler).ServeHTTP(recorder, request)
		if recorder.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusForbidden)
		}
	})
}

func TestConnectRegistersMetadataAndReceivesBroadcast(t *testing.T) {
	roomID := uuid.New()
	userID := uuid.New()
	claims := &tokenjwt.Claims{UserID: userID, Role: "participant"}
	authorizer := &roomAuthorizerStub{allowed: true}
	hub := NewHub()
	server := httptest.NewServer(websocketTestRouter(NewHandler(
		hub,
		tokenParserStub{claims: claims},
		authorizer,
		"http://localhost:5173",
	)))
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/rooms/" + roomID.String() + "?token=valid"
	headers := http.Header{"Origin": []string{"http://localhost:5173"}}
	conn, response, err := websocket.DefaultDialer.Dial(url, headers)
	if err != nil {
		if response != nil {
			t.Fatalf("dial websocket: %v (status %d)", err, response.StatusCode)
		}
		t.Fatalf("dial websocket: %v", err)
	}
	defer conn.Close()

	waitFor(t, func() bool { return hub.ConnectionCount(roomID) == 1 })
	if authorizer.roomID != roomID || authorizer.userID != userID || authorizer.role != "participant" {
		t.Fatalf("unexpected authorization metadata: room=%s user=%s role=%q", authorizer.roomID, authorizer.userID, authorizer.role)
	}

	hub.Broadcast(roomID, Event{
		Type: EventParticipantJoined,
		Payload: ParticipantJoinedPayload{
			RoomID: roomID,
			Player: Player{UserID: userID, DisplayName: "Ali"},
		},
	})
	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	var event struct {
		Type string `json:"type"`
	}
	if err := conn.ReadJSON(&event); err != nil {
		t.Fatalf("read event: %v", err)
	}
	if event.Type != EventParticipantJoined {
		t.Fatalf("event type = %q, want %q", event.Type, EventParticipantJoined)
	}

	if err := conn.Close(); err != nil {
		t.Fatalf("close connection: %v", err)
	}
	waitFor(t, func() bool { return hub.ConnectionCount(roomID) == 0 })
}

func websocketTestRouter(handler *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler.RegisterRoutes(router)
	return router
}

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("condition was not met before timeout")
}
