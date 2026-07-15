package quiz

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"quiz-backend/internal/http/api"
	"quiz-backend/internal/http/middleware"
)

var serviceErrors = []api.ErrorMapping{
	api.Map(ErrInvalidTitle, http.StatusBadRequest, "title must not be empty"),
	api.Map(ErrInvalidTimeLimit, http.StatusBadRequest, "default_time_limit_seconds must be between 5 and 300"),
	api.Map(ErrInvalidStatus, http.StatusBadRequest, "invalid status"),
	api.Map(ErrCategoryNotFound, http.StatusBadRequest, "category not found"),
	api.Map(ErrNotFound, http.StatusNotFound, "quiz not found"),
	api.Map(ErrForbidden, http.StatusForbidden, "forbidden"),
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router *gin.Engine, authMiddleware gin.HandlerFunc) {
	quizzes := router.Group("/quizzes", authMiddleware)
	quizzes.POST("", middleware.RequireRole("organizer"), h.Create)
	quizzes.GET("/my", middleware.RequireRole("organizer"), h.ListMine)
	quizzes.GET("/:id", h.Get)
	quizzes.PATCH("/:id", middleware.RequireRole("organizer"), h.Update)
	quizzes.DELETE("/:id", middleware.RequireRole("organizer"), h.Delete)
}

func (h *Handler) Create(c *gin.Context) {
	organizerID, ok := api.UserID(c)
	if !ok {
		return
	}

	var req CreateRequest
	if !api.Bind(c, &req) {
		return
	}

	item, err := h.service.Create(c.Request.Context(), organizerID, req)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}

	api.JSON(c, http.StatusCreated, item)
}

func (h *Handler) ListMine(c *gin.Context) {
	organizerID, ok := api.UserID(c)
	if !ok {
		return
	}

	items, err := h.service.ListMine(c.Request.Context(), organizerID)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}

	api.JSON(c, http.StatusOK, items)
}

func (h *Handler) Get(c *gin.Context) {
	id, ok := api.UUIDParam(c, "id", "invalid quiz id")
	if !ok {
		return
	}

	currentUserID, currentUserRole, ok := api.User(c)
	if !ok {
		return
	}

	item, err := h.service.Get(c.Request.Context(), id, currentUserID, currentUserRole)
	if err != nil {
		api.HandleError(c, err, serviceErrors)
		return
	}

	api.JSON(c, http.StatusOK, item)
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := api.UUIDParam(c, "id", "invalid quiz id")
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

	api.JSON(c, http.StatusOK, item)
}

func (h *Handler) Delete(c *gin.Context) {
	id, ok := api.UUIDParam(c, "id", "invalid quiz id")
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
