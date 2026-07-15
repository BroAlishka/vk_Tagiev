package identity

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"quiz-backend/internal/http/api"
)

var registerErrors = []api.ErrorMapping{
	api.Map(ErrEmailAlreadyExists, http.StatusConflict, "email already exists"),
	api.Map(ErrInvalidEmail, http.StatusBadRequest, "invalid email"),
	api.Map(ErrInvalidPassword, http.StatusBadRequest, "password must be at least 6 characters"),
	api.Map(ErrInvalidName, http.StatusBadRequest, "name must not be empty"),
	api.Map(ErrInvalidRole, http.StatusBadRequest, "invalid role"),
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router *gin.Engine, authMiddleware gin.HandlerFunc) {
	auth := router.Group("/auth")
	auth.POST("/register", h.Register)
	auth.POST("/login", h.Login)

	router.GET("/me", authMiddleware, h.Me)
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if !api.Bind(c, &req) {
		return
	}

	user, err := h.service.Register(c.Request.Context(), req)
	if err != nil {
		api.HandleError(c, err, registerErrors)
		return
	}

	api.JSON(c, http.StatusCreated, NewUserResponse(user, true))
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if !api.Bind(c, &req) {
		return
	}

	accessToken, user, err := h.service.Login(c.Request.Context(), req)
	if err != nil {
		api.HandleError(c, err, []api.ErrorMapping{api.Map(ErrInvalidCredentials, http.StatusUnauthorized, "invalid email or password")})
		return
	}

	api.JSON(c, http.StatusOK, LoginResponse{
		AccessToken: accessToken,
		User:        NewUserResponse(user, false),
	})
}

func (h *Handler) Me(c *gin.Context) {
	userID, ok := api.UserID(c)
	if !ok {
		return
	}

	user, err := h.service.GetByID(c.Request.Context(), userID)
	if err != nil {
		api.HandleError(c, err, []api.ErrorMapping{api.Map(ErrUserNotFound, http.StatusUnauthorized, "unauthorized")})
		return
	}

	api.JSON(c, http.StatusOK, NewUserResponse(user, true))
}
