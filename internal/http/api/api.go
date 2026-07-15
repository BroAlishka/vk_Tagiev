package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"quiz-backend/internal/http/middleware"
)

type ErrorMapping struct {
	Err     error
	Status  int
	Message string
}

func Map(err error, status int, message string) ErrorMapping {
	return ErrorMapping{Err: err, Status: status, Message: message}
}

func JSON(c *gin.Context, status int, data any) {
	c.JSON(status, data)
}

func Error(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": message})
}

func HandleError(c *gin.Context, err error, mappings []ErrorMapping) {
	for _, mapping := range mappings {
		if errors.Is(err, mapping.Err) {
			Error(c, mapping.Status, mapping.Message)
			return
		}
	}
	Error(c, http.StatusInternalServerError, "internal server error")
}

func Bind(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		Error(c, http.StatusBadRequest, "invalid request data")
		return false
	}
	return true
}

func UUIDParam(c *gin.Context, name, message string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		Error(c, http.StatusBadRequest, message)
		return uuid.Nil, false
	}
	return id, true
}

func UserID(c *gin.Context) (uuid.UUID, bool) {
	id, ok := middleware.GetUserID(c)
	if !ok {
		Error(c, http.StatusUnauthorized, "unauthorized")
	}
	return id, ok
}

func User(c *gin.Context) (uuid.UUID, string, bool) {
	id, ok := UserID(c)
	if !ok {
		return uuid.Nil, "", false
	}
	role, ok := middleware.GetUserRole(c)
	if !ok {
		Error(c, http.StatusUnauthorized, "unauthorized")
		return uuid.Nil, "", false
	}
	return id, role, true
}
