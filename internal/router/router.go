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
	retweetRepository := repository.NewRetweetRepository(conn)
	followRepository := repository.NewFollowRepository(conn)
	bookmarkRepository := repository.NewBookmarkRepository(conn)
	messageRepository := repository.NewMessageRepository(conn)
	activationMailer := services.NewSMTPActivationMailerFromEnv()
	authService := services.NewAuthService(userRepository, activationMailer)
	sessionService := services.NewSessionService(sessionRepository)
	tweetService := services.NewTweetService(tweetRepository)
	likeService := services.NewLikeService(likeRepository, tweetRepository)
	retweetService := services.NewRetweetService(retweetRepository, tweetRepository, userRepository)
	followService := services.NewFollowService(followRepository, userRepository)
	bookmarkService := services.NewBookmarkService(bookmarkRepository, tweetRepository)
	messageService := services.NewMessageService(messageRepository, userRepository)
	userService := services.NewUserService(userRepository)
	authHandler := handlers.NewAuthHandler(authService, sessionService)
	tweetHandler := handlers.NewTweetHandler(sessionService, tweetService)
	likeHandler := handlers.NewLikeHandler(sessionService, likeService)
	retweetHandler := handlers.NewRetweetHandler(sessionService, retweetService)
	followHandler := handlers.NewFollowHandler(sessionService, followService)
	bookmarkHandler := handlers.NewBookmarkHandler(sessionService, bookmarkService)
	messageHandler := handlers.NewMessageHandler(sessionService, messageService)
	userHandler := handlers.NewUserHandler(userService, sessionService)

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
	r.POST("/tweets/:id/retweet", retweetHandler.Retweet)
	r.DELETE("/tweets/:id/retweet", retweetHandler.Unretweet)
	r.POST("/tweets/:id/bookmark", bookmarkHandler.Bookmark)
	r.DELETE("/tweets/:id/bookmark", bookmarkHandler.Unbookmark)
	r.GET("/users/:id", userHandler.Show)
	r.DELETE("/users/me", userHandler.Withdraw)
	r.GET("/users/:id/retweets", retweetHandler.ListByUser)
	r.POST("/users/:id/follow", followHandler.Follow)
	r.DELETE("/users/:id/follow", followHandler.Unfollow)
	r.GET("/users/:id/following", followHandler.ListFollowing)
	r.GET("/users/:id/followers", followHandler.ListFollowers)
	r.GET("/bookmarks", bookmarkHandler.List)
	r.POST("/groups", messageHandler.CreateGroup)
	r.GET("/groups", messageHandler.ListGroups)
	r.POST("/groups/:id/messages", messageHandler.CreateMessage)
	r.GET("/groups/:id/messages", messageHandler.ListMessages)

	return r
}
