package question

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"quiz-backend/internal/http/api"
	"quiz-backend/internal/http/middleware"
)

var serviceErrors = []api.ErrorMapping{
	api.Map(ErrQuizNotFound, http.StatusNotFound, "quiz not found"),
	api.Map(ErrNotFound, http.StatusNotFound, "question not found"),
	api.Map(ErrForbidden, http.StatusForbidden, "forbidden"),
	api.Map(ErrInvalidText, http.StatusBadRequest, "text must not be empty"),
	api.Map(ErrInvalidType, http.StatusBadRequest, "invalid question type"),
	api.Map(ErrInvalidPosition, http.StatusBadRequest, "position must be greater than or equal to 1"),
	api.Map(ErrInvalidPoints, http.StatusBadRequest, "points must be greater than or equal to 1"),
	api.Map(ErrInvalidTimeLimit, http.StatusBadRequest, "time_limit_seconds must be null or between 5 and 300"),
	api.Map(ErrCategoryNotLinked, http.StatusBadRequest, "category must exist and be linked to quiz"),
	api.Map(ErrInvalidOptionsCount, http.StatusBadRequest, "options count must be between 2 and 8"),
	api.Map(ErrInvalidOptionText, http.StatusBadRequest, "option text must not be empty"),
	api.Map(ErrInvalidOptionPosition, http.StatusBadRequest, "option position must be greater than or equal to 1"),
	api.Map(ErrDuplicateOptionPosition, http.StatusBadRequest, "option positions must be unique"),
	api.Map(ErrInvalidCorrectOptions, http.StatusBadRequest, "invalid correct options count"),
	api.Map(ErrPositionAlreadyExists, http.StatusConflict, "position already exists"),
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router *gin.Engine, authMiddleware gin.HandlerFunc) {
	quizQuestions := router.Group("/quizzes/:id/questions", authMiddleware)
	quizQuestions.POST("", middleware.RequireRole("organizer"), h.Create)
	quizQuestions.GET("", h.ListByQuiz)

	questions := router.Group("/questions", authMiddleware)
	questions.GET("/:id", h.Get)
	questions.PATCH("/:id", middleware.RequireRole("organizer"), h.Update)
	questions.DELETE("/:id", middleware.RequireRole("organizer"), h.Delete)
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

	var req CreateRequest
	if !api.Bind(c, &req) {
		return
	}

	item, err := h.service.Create(c.Request.Context(), quizID, organizerID, req)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}

	api.JSON(c, http.StatusCreated, NewResponse(item, true))
}

func (h *Handler) ListByQuiz(c *gin.Context) {
	quizID, ok := api.UUIDParam(c, "id", "invalid quiz id")
	if !ok {
		return
	}

	currentUserID, currentUserRole, ok := api.User(c)
	if !ok {
		return
	}

	items, includeCorrectAnswers, err := h.service.ListByQuiz(c.Request.Context(), quizID, currentUserID, currentUserRole)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}

	api.JSON(c, http.StatusOK, NewListResponse(items, includeCorrectAnswers))
}

func (h *Handler) Get(c *gin.Context) {
	id, ok := api.UUIDParam(c, "id", "invalid question id")
	if !ok {
		return
	}

	currentUserID, currentUserRole, ok := api.User(c)
	if !ok {
		return
	}

	item, includeCorrectAnswers, err := h.service.Get(c.Request.Context(), id, currentUserID, currentUserRole)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}

	api.JSON(c, http.StatusOK, NewResponse(item, includeCorrectAnswers))
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := api.UUIDParam(c, "id", "invalid question id")
	if !ok {
		return
	}

	organizerID, ok := api.UserID(c)
	if !ok {
		return
	}

	var req UpdateRequest
	if !api.Bind(c, &req) {
		return
	}

	item, err := h.service.Update(c.Request.Context(), id, organizerID, req)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}

	api.JSON(c, http.StatusOK, NewResponse(item, true))
}

func (h *Handler) Delete(c *gin.Context) {
	id, ok := api.UUIDParam(c, "id", "invalid question id")
	if !ok {
		return
	}

	organizerID, ok := api.UserID(c)
	if !ok {
		return
	}

	if err := h.service.Delete(c.Request.Context(), id, organizerID); err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}

	c.Status(http.StatusNoContent)
}
