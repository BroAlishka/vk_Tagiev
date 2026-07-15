package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"quiz-backend/internal/config"
	"quiz-backend/internal/db"
	"quiz-backend/internal/domain/answer"
	"quiz-backend/internal/domain/category"
	"quiz-backend/internal/domain/identity"
	"quiz-backend/internal/domain/question"
	"quiz-backend/internal/domain/quiz"
	"quiz-backend/internal/domain/room"
	"quiz-backend/internal/http/middleware"
	tokenjwt "quiz-backend/internal/pkg/jwt"
	"quiz-backend/internal/ws"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	pool, err := db.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer pool.Close()

	tokenManager := tokenjwt.NewManager(cfg.JWTSecret, cfg.JWTTTL)

	userRepo := identity.NewPostgresRepository(pool)
	userService := identity.NewService(userRepo, tokenManager)
	userHandler := identity.NewHandler(userService)

	categoryRepo := category.NewPostgresRepository(pool)
	categoryHandler := category.NewHandler(categoryRepo)

	quizRepo := quiz.NewPostgresRepository(pool)
	quizService := quiz.NewService(quizRepo)
	quizHandler := quiz.NewHandler(quizService)

	questionRepo := question.NewPostgresRepository(pool)
	questionService := question.NewService(questionRepo)
	questionHandler := question.NewHandler(questionService)

	roomRepo := room.NewPostgresRepository(pool)
	roomService := room.NewService(roomRepo)

	answerRepo := answer.NewPostgresRepository(pool)
	answerService := answer.NewService(answerRepo)

	websocketHub := ws.NewHub()
	leaderboardProvider := room.LeaderboardProvider(func(
		ctx context.Context,
		roomID uuid.UUID,
		userID uuid.UUID,
		role string,
	) ([]ws.LeaderboardEntry, error) {
		items, err := answerService.Leaderboard(ctx, roomID, userID, role)
		if err != nil {
			return nil, err
		}

		result := make([]ws.LeaderboardEntry, 0, len(items))
		for _, item := range items {
			result = append(result, ws.LeaderboardEntry{
				UserID:      item.UserID,
				DisplayName: item.DisplayName,
				Points:      item.Points,
			})
		}
		return result, nil
	})
	roomHandler := room.NewHandler(roomService, websocketHub, leaderboardProvider)
	answerHandler := answer.NewHandler(answerService, websocketHub)
	websocketHandler := ws.NewHandler(websocketHub, tokenManager, roomService, cfg.FrontendOrigin)

	router := gin.New()
	router.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipQueryString: true}), gin.Recovery())
	router.Use(middleware.CORS(cfg.FrontendOrigin))
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	authMiddleware := middleware.Auth(tokenManager)
	userHandler.RegisterRoutes(router, authMiddleware)
	categoryHandler.RegisterRoutes(router, authMiddleware)
	quizHandler.RegisterRoutes(router, authMiddleware)
	questionHandler.RegisterRoutes(router, authMiddleware)
	roomHandler.RegisterRoutes(router, authMiddleware)
	answerHandler.RegisterRoutes(router, authMiddleware)
	websocketHandler.RegisterRoutes(router)

	addr := ":" + cfg.HTTPPort
	log.Printf("server started on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
