package main

import (
	"testing"

	"github.com/gin-gonic/gin"

	"quiz-backend/internal/domain/answer"
	"quiz-backend/internal/domain/category"
	"quiz-backend/internal/domain/identity"
	"quiz-backend/internal/domain/question"
	"quiz-backend/internal/domain/quiz"
	"quiz-backend/internal/domain/room"
	"quiz-backend/internal/ws"
)

func TestAllRoutesCanBeRegisteredTogether(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	authMiddleware := func(c *gin.Context) { c.Next() }

	identity.NewHandler(nil).RegisterRoutes(router, authMiddleware)
	category.NewHandler(nil).RegisterRoutes(router, authMiddleware)
	quiz.NewHandler(nil).RegisterRoutes(router, authMiddleware)
	question.NewHandler(nil).RegisterRoutes(router, authMiddleware)
	room.NewHandler(nil, nil, nil).RegisterRoutes(router, authMiddleware)
	answer.NewHandler(nil, nil).RegisterRoutes(router, authMiddleware)
	ws.NewHandler(ws.NewHub(), nil, nil).RegisterRoutes(router)

	wanted := map[string]bool{
		"POST /quizzes/:id/questions":                   false,
		"POST /quizzes/:id/rooms":                       false,
		"POST /rooms/:id/answers":                       false,
		"GET /rooms/:id/leaderboard":                    false,
		"GET /rooms/:id/my-answer/:question_session_id": false,
		"GET /ws/rooms/:room_id":                        false,
	}
	for _, route := range router.Routes() {
		key := route.Method + " " + route.Path
		if _, exists := wanted[key]; exists {
			wanted[key] = true
		}
	}
	for route, found := range wanted {
		if !found {
			t.Errorf("route was not registered: %s", route)
		}
	}
}
