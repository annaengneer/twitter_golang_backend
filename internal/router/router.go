package router

import (
	"golang_twitter/internal/handlers"
	"golang_twitter/internal/repository"
	"golang_twitter/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

func New(conn *pgx.Conn, redisClient *redis.Client) *gin.Engine {
	r := gin.Default()
	userRepository := repository.NewUserRepository(conn)
	sessionRepository := repository.NewSessionRepository(redisClient)
	tweetRepository := repository.NewTweetRepository(conn)
	likeRepository := repository.NewLikeRepository(conn)
	activationMailer := services.NewSMTPActivationMailerFromEnv()
	authService := services.NewAuthService(userRepository, activationMailer)
	sessionService := services.NewSessionService(sessionRepository)
	tweetService := services.NewTweetService(tweetRepository)
	likeService := services.NewLikeService(likeRepository, tweetRepository)
	userService := services.NewUserService(userRepository)
	authHandler := handlers.NewAuthHandler(authService, sessionService)
	tweetHandler := handlers.NewTweetHandler(sessionService, tweetService)
	likeHandler := handlers.NewLikeHandler(sessionService, likeService)
	userHandler := handlers.NewUserHandler(userService)

	r.GET("/health_check", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	r.POST("/signup", authHandler.Signup)
	r.GET("/activate", authHandler.Activate)
	r.POST("/login", authHandler.Login)
	r.POST("/tweets", tweetHandler.Create)
	r.GET("/tweets", tweetHandler.List)
	r.GET("/tweets/:id", tweetHandler.Show)
	r.POST("/tweets/:id/like", likeHandler.Like)
	r.DELETE("/tweets/:id/like", likeHandler.Unlike)
	r.GET("/users/:id", userHandler.Show)

	return r
}
