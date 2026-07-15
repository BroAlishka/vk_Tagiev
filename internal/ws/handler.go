package ws

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"quiz-backend/internal/http/api"
	"quiz-backend/internal/http/middleware"
	tokenjwt "quiz-backend/internal/pkg/jwt"
)

type TokenParser interface {
	Parse(token string) (*tokenjwt.Claims, error)
}

type RoomAuthorizer interface {
	CanAccessRoom(ctx context.Context, roomID, userID uuid.UUID, role string) (bool, error)
}

type Handler struct {
	hub        *Hub
	tokens     TokenParser
	authorizer RoomAuthorizer
	upgrader   websocket.Upgrader
}

func NewHandler(hub *Hub, tokens TokenParser, authorizer RoomAuthorizer, allowedOrigins ...string) *Handler {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
	if len(allowedOrigins) > 0 {
		upgrader.CheckOrigin = checkOrigin(allowedOrigins[0])
	}

	return &Handler{
		hub:        hub,
		tokens:     tokens,
		authorizer: authorizer,
		upgrader:   upgrader,
	}
}

func checkOrigin(allowedOrigin string) func(*http.Request) bool {
	allowedOrigin = strings.TrimRight(strings.TrimSpace(allowedOrigin), "/")
	return func(r *http.Request) bool {
		origin := strings.TrimRight(strings.TrimSpace(r.Header.Get("Origin")), "/")
		if origin == "" || origin == allowedOrigin {
			return true
		}

		parsed, err := url.Parse(origin)
		return err == nil && parsed.Host == r.Host
	}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	router.GET("/ws/rooms/:room_id", h.Connect)
}

func (h *Handler) Connect(c *gin.Context) {
	roomID, err := uuid.Parse(c.Param("room_id"))
	if err != nil {
		api.Error(c, http.StatusBadRequest, "invalid room id")
		return
	}
	token := websocketToken(c.Request)
	if token == "" {
		api.Error(c, http.StatusUnauthorized, "missing token")
		return
	}
	claims, err := h.tokens.Parse(token)
	if err != nil {
		api.Error(c, http.StatusUnauthorized, "invalid token")
		return
	}
	allowed, err := h.authorizer.CanAccessRoom(c.Request.Context(), roomID, claims.UserID, claims.Role)
	if err != nil {
		api.Error(c, http.StatusInternalServerError, "internal server error")
		return
	}
	if !allowed {
		api.Error(c, http.StatusForbidden, "forbidden")
		return
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	client := NewClient(h.hub, conn, claims.UserID, claims.Role, roomID)
	h.hub.Register(client)
	go client.writePump()
	client.readPump()
}

func websocketToken(r *http.Request) string {
	if token := strings.TrimSpace(r.URL.Query().Get("token")); token != "" {
		return token
	}

	token, _ := middleware.BearerToken(r.Header.Get("Authorization"))
	return token
}
