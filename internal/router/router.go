package router

import (
	"golang_twitter/internal/handlers"
	"golang_twitter/internal/repository"
	"golang_twitter/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func New(conn *pgx.Conn) *gin.Engine {
	r := gin.Default()
	userRepository := repository.NewUserRepository(conn)
	authService := services.NewAuthService(userRepository)
	authHandler := handlers.NewAuthHandler(authService)

	r.GET("/health_check", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	r.POST("/signup", authHandler.Signup)
	r.POST("/login", authHandler.Login)

	return r
}
