package category

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"quiz-backend/internal/http/api"
)

type Handler struct {
	repo Repository
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) RegisterRoutes(router *gin.Engine, authMiddleware gin.HandlerFunc) {
	router.GET("/categories", authMiddleware, h.List)
}

func (h *Handler) List(c *gin.Context) {
	items, err := h.repo.List(c.Request.Context())
	if err != nil {
		api.Error(c, http.StatusInternalServerError, "internal server error")
		return
	}

	api.JSON(c, http.StatusOK, items)
}
