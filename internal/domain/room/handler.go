package room

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"quiz-backend/internal/http/api"
	"quiz-backend/internal/http/middleware"
	"quiz-backend/internal/ws"
)

var serviceErrors = []api.ErrorMapping{
	api.Map(ErrQuizNotFound, http.StatusNotFound, "quiz not found"),
	api.Map(ErrNotFound, http.StatusNotFound, "room not found"),
	api.Map(ErrForbidden, http.StatusForbidden, "forbidden"),
	api.Map(ErrQuizNotPublished, http.StatusBadRequest, "quiz must be published"),
	api.Map(ErrQuizHasNoQuestions, http.StatusBadRequest, "quiz must have at least one question"),
	api.Map(ErrInvalidDisplayName, http.StatusBadRequest, "display_name length must be between 1 and 40"),
	api.Map(ErrRoomNotJoinable, http.StatusConflict, "room is not waiting"),
	api.Map(ErrRoomCannotBeCancelled, http.StatusConflict, "only waiting room can be cancelled"),
	api.Map(ErrRoomCannotBeStarted, http.StatusConflict, "only waiting room can be started"),
	api.Map(ErrRoomHasNoParticipants, http.StatusBadRequest, "room must have at least one participant"),
	api.Map(ErrRoomNotActive, http.StatusConflict, "room is not active"),
	api.Map(ErrNoActiveQuestion, http.StatusNotFound, "no active question"),
	api.Map(ErrCodeGenerationFailed, http.StatusInternalServerError, "failed to generate unique room code"),
}

type LeaderboardProvider func(ctx context.Context, roomID, userID uuid.UUID, role string) ([]ws.LeaderboardEntry, error)

type Handler struct {
	service     *Service
	events      ws.Broadcaster
	leaderboard LeaderboardProvider
}

func NewHandler(service *Service, events ws.Broadcaster, leaderboard LeaderboardProvider) *Handler {
	return &Handler{service: service, events: events, leaderboard: leaderboard}
}

func (h *Handler) RegisterRoutes(router *gin.Engine, authMiddleware gin.HandlerFunc) {
	quizRooms := router.Group("/quizzes/:id/rooms", authMiddleware)
	quizRooms.POST("", middleware.RequireRole("organizer"), h.Create)

	rooms := router.Group("/rooms", authMiddleware)
	rooms.POST("/join", middleware.RequireRole("participant"), h.Join)
	rooms.GET("/history", h.ListHistory)
	rooms.GET("/:id", h.Get)
	rooms.GET("/:id/players", h.ListPlayers)
	rooms.POST("/:id/cancel", middleware.RequireRole("organizer"), h.Cancel)
	rooms.POST("/:id/start", middleware.RequireRole("organizer"), h.Start)
	rooms.POST("/:id/next-question", middleware.RequireRole("organizer"), h.NextQuestion)
	rooms.POST("/:id/finish", middleware.RequireRole("organizer"), h.Finish)
	rooms.GET("/:id/current-question", h.GetCurrentQuestion)
}

func (h *Handler) ListHistory(c *gin.Context) {
	userID, role, ok := api.User(c)
	if !ok {
		return
	}
	items, err := h.service.ListHistory(c.Request.Context(), userID, role)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}
	api.JSON(c, http.StatusOK, NewHistoryResponse(items))
}

func (h *Handler) Create(c *gin.Context) {
	quizID, ok := api.UUIDParam(c, "id", "invalid quiz id")
	if !ok {
		return
	}

	organizerID, ok := api.UserID(c)
	if !ok {
		return
	}

	item, err := h.service.Create(c.Request.Context(), quizID, organizerID)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}

	api.JSON(c, http.StatusCreated, NewRoomResponse(item, false))
}

func (h *Handler) Get(c *gin.Context) {
	id, ok := api.UUIDParam(c, "id", "invalid room id")
	if !ok {
		return
	}

	userID, ok := api.UserID(c)
	if !ok {
		return
	}

	item, err := h.service.Get(c.Request.Context(), id, userID)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}

	api.JSON(c, http.StatusOK, NewRoomResponse(item, true))
}

func (h *Handler) Join(c *gin.Context) {
	userID, ok := api.UserID(c)
	if !ok {
		return
	}

	var req JoinRequest
	if !api.Bind(c, &req) {
		return
	}

	item, player, created, err := h.service.Join(c.Request.Context(), req.Code, req.DisplayName, userID)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}

	api.JSON(c, status, JoinResponse{
		Room:   NewRoomJoinResponse(item),
		Player: NewPlayerResponse(player, true),
	})
	if created && h.events != nil {
		h.events.Broadcast(item.ID, ws.Event{
			Type: ws.EventParticipantJoined,
			Payload: ws.ParticipantJoinedPayload{
				RoomID: item.ID,
				Player: ws.Player{UserID: player.UserID, DisplayName: player.DisplayName},
			},
		})
	}
}

func (h *Handler) ListPlayers(c *gin.Context) {
	id, ok := api.UUIDParam(c, "id", "invalid room id")
	if !ok {
		return
	}

	userID, ok := api.UserID(c)
	if !ok {
		return
	}

	items, err := h.service.ListPlayers(c.Request.Context(), id, userID)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}

	api.JSON(c, http.StatusOK, NewPlayerListResponse(items))
}

func (h *Handler) Cancel(c *gin.Context) {
	id, ok := api.UUIDParam(c, "id", "invalid room id")
	if !ok {
		return
	}

	organizerID, ok := api.UserID(c)
	if !ok {
		return
	}

	item, err := h.service.Cancel(c.Request.Context(), id, organizerID)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}

	api.JSON(c, http.StatusOK, NewCancelResponse(item))
}

func (h *Handler) Start(c *gin.Context) {
	id, organizerID, ok := liveControlParams(c)
	if !ok {
		return
	}
	item, session, err := h.service.Start(c.Request.Context(), id, organizerID)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}
	api.JSON(c, http.StatusOK, NewRoomControlResponse(item, session))
	h.broadcastCurrentQuestion(c.Request.Context(), id, organizerID, ws.EventQuizStarted)
}

func (h *Handler) NextQuestion(c *gin.Context) {
	id, organizerID, ok := liveControlParams(c)
	if !ok {
		return
	}
	item, session, finishedSessionID, err := h.service.NextQuestion(c.Request.Context(), id, organizerID)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}
	api.JSON(c, http.StatusOK, NewRoomControlResponse(item, session))
	h.broadcastQuestionFinished(id, finishedSessionID)
	if session != nil {
		h.broadcastCurrentQuestion(c.Request.Context(), id, organizerID, ws.EventQuestionStarted)
	} else {
		h.broadcastQuizFinished(c.Request.Context(), id, organizerID)
	}
}

func (h *Handler) Finish(c *gin.Context) {
	id, organizerID, ok := liveControlParams(c)
	if !ok {
		return
	}
	item, finishedSessionID, err := h.service.Finish(c.Request.Context(), id, organizerID)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}
	api.JSON(c, http.StatusOK, NewRoomControlResponse(item, nil))
	h.broadcastQuestionFinished(id, finishedSessionID)
	h.broadcastQuizFinished(c.Request.Context(), id, organizerID)
}

func (h *Handler) broadcastCurrentQuestion(ctx context.Context, roomID, organizerID uuid.UUID, eventType string) {
	if h.events == nil {
		return
	}
	item, err := h.service.GetCurrentQuestion(ctx, roomID, organizerID, "organizer")
	if err != nil {
		log.Printf("load current question for websocket event %q: %v", eventType, err)
		return
	}
	options := make([]ws.LiveOption, 0, len(item.Question.Options))
	for _, option := range item.Question.Options {
		options = append(options, ws.LiveOption{
			ID: option.ID, Text: option.Text, Position: option.Position,
		})
	}
	h.events.Broadcast(roomID, ws.Event{
		Type: eventType,
		Payload: ws.QuestionStartedPayload{
			RoomID:            roomID,
			QuestionSessionID: item.SessionID,
			Question: ws.LiveQuestion{
				ID:               item.Question.ID,
				Text:             item.Question.Text,
				ImageURL:         item.Question.ImageURL,
				Type:             string(item.Question.Type),
				TimeLimitSeconds: int(item.EndsAt.Sub(item.StartedAt).Seconds()),
				Position:         item.Question.Position,
				Points:           item.Question.Points,
				Options:          options,
			},
			StartedAt: item.StartedAt,
			EndsAt:    item.EndsAt,
		},
	})
}

func (h *Handler) broadcastQuestionFinished(roomID uuid.UUID, sessionID *uuid.UUID) {
	if h.events == nil || sessionID == nil {
		return
	}
	h.events.Broadcast(roomID, ws.Event{
		Type: ws.EventQuestionFinished,
		Payload: ws.QuestionFinishedPayload{
			RoomID: roomID, QuestionSessionID: *sessionID,
		},
	})
}

func (h *Handler) broadcastQuizFinished(ctx context.Context, roomID, organizerID uuid.UUID) {
	if h.events == nil {
		return
	}
	leaderboard := make([]ws.LeaderboardEntry, 0)
	if h.leaderboard != nil {
		items, err := h.leaderboard(ctx, roomID, organizerID, "organizer")
		if err != nil {
			log.Printf("load leaderboard for websocket quiz_finished event: %v", err)
		} else {
			leaderboard = items
		}
	}
	h.events.Broadcast(roomID, ws.Event{
		Type: ws.EventQuizFinished,
		Payload: ws.LeaderboardPayload{
			RoomID: roomID, Leaderboard: leaderboard,
		},
	})
}

func (h *Handler) GetCurrentQuestion(c *gin.Context) {
	id, ok := api.UUIDParam(c, "id", "invalid room id")
	if !ok {
		return
	}
	userID, role, ok := api.User(c)
	if !ok {
		return
	}
	item, err := h.service.GetCurrentQuestion(c.Request.Context(), id, userID, role)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}
	api.JSON(c, http.StatusOK, NewCurrentQuestionResponse(item))
}

func liveControlParams(c *gin.Context) (uuid.UUID, uuid.UUID, bool) {
	id, ok := api.UUIDParam(c, "id", "invalid room id")
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	userID, ok := api.UserID(c)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	return id, userID, true
}
