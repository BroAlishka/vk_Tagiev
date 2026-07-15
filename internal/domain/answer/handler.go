package answer

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"quiz-backend/internal/http/api"
	"quiz-backend/internal/http/middleware"
	"quiz-backend/internal/ws"
)

var serviceErrors = []api.ErrorMapping{
	api.Map(ErrRoomNotFound, http.StatusNotFound, "room not found"),
	api.Map(ErrQuestionSessionNotFound, http.StatusNotFound, "question session not found"),
	api.Map(ErrInvalidQuestionSessionID, http.StatusBadRequest, "invalid question_session_id"),
	api.Map(ErrAnswerNotFound, http.StatusNotFound, "answer not found"),
	api.Map(ErrForbidden, http.StatusForbidden, "forbidden"),
	api.Map(ErrQuestionExpired, http.StatusGone, "question time expired"),
	api.Map(ErrAlreadyAnswered, http.StatusConflict, "question already answered"),
	api.Map(ErrRoomNotActive, http.StatusBadRequest, "room is not active"),
	api.Map(ErrQuestionSessionNotActive, http.StatusBadRequest, "question session is not active"),
	api.Map(ErrQuestionMismatch, http.StatusBadRequest, "question session does not match current question"),
	api.Map(ErrNoSelectedOptions, http.StatusBadRequest, "selected_option_ids must not be empty"),
	api.Map(ErrDuplicateOptions, http.StatusBadRequest, "selected_option_ids must be unique"),
	api.Map(ErrInvalidSelectedOptions, http.StatusBadRequest, "selected options must belong to current question"),
	api.Map(ErrInvalidSingleSelection, http.StatusBadRequest, "single question requires exactly one selected option"),
}

type Handler struct {
	service *Service
	events  ws.Broadcaster
}

func NewHandler(service *Service, events ws.Broadcaster) *Handler {
	return &Handler{service: service, events: events}
}

func (h *Handler) RegisterRoutes(router *gin.Engine, authMiddleware gin.HandlerFunc) {
	rooms := router.Group("/rooms", authMiddleware)
	rooms.POST("/:id/answers", middleware.RequireRole("participant"), h.Submit)
	rooms.GET("/:id/leaderboard", h.Leaderboard)
	rooms.GET("/:id/my-answer/:question_session_id", middleware.RequireRole("participant"), h.GetMyAnswer)
}

func (h *Handler) Submit(c *gin.Context) {
	roomID, ok := api.UUIDParam(c, "id", "invalid room id")
	if !ok {
		return
	}
	userID, ok := api.UserID(c)
	if !ok {
		return
	}

	var req SubmitRequest
	if !api.Bind(c, &req) {
		return
	}
	item, err := h.service.Submit(c.Request.Context(), roomID, userID, req)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}
	api.JSON(c, http.StatusCreated, NewSubmitResponse(item))
	h.broadcastLeaderboard(c, roomID, userID)
}

func (h *Handler) broadcastLeaderboard(c *gin.Context, roomID, userID uuid.UUID) {
	if h.events == nil {
		return
	}
	items, err := h.service.Leaderboard(c.Request.Context(), roomID, userID, "participant")
	if err != nil {
		log.Printf("load leaderboard for websocket event: %v", err)
		return
	}
	leaderboard := make([]ws.LeaderboardEntry, 0, len(items))
	for _, item := range items {
		leaderboard = append(leaderboard, ws.LeaderboardEntry{
			UserID: item.UserID, DisplayName: item.DisplayName, Points: item.Points,
		})
	}
	h.events.Broadcast(roomID, ws.Event{
		Type: ws.EventLeaderboardUpdated,
		Payload: ws.LeaderboardPayload{
			RoomID: roomID, Leaderboard: leaderboard,
		},
	})
}

func (h *Handler) Leaderboard(c *gin.Context) {
	roomID, ok := api.UUIDParam(c, "id", "invalid room id")
	if !ok {
		return
	}
	userID, role, ok := api.User(c)
	if !ok {
		return
	}
	items, err := h.service.Leaderboard(c.Request.Context(), roomID, userID, role)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}
	api.JSON(c, http.StatusOK, items)
}

func (h *Handler) GetMyAnswer(c *gin.Context) {
	roomID, ok := api.UUIDParam(c, "id", "invalid room id")
	if !ok {
		return
	}
	questionSessionID, ok := api.UUIDParam(c, "question_session_id", "invalid question session id")
	if !ok {
		return
	}
	userID, ok := api.UserID(c)
	if !ok {
		return
	}
	item, err := h.service.GetMyAnswer(c.Request.Context(), roomID, userID, questionSessionID)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}
	api.JSON(c, http.StatusOK, NewMyAnswerResponse(item))
}
