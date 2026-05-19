package router

import (
	"golang_twitter/internal/handlers"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func New(conn *pgx.Conn) *gin.Engine {
	r := gin.Default()
	authHandler := handlers.NewAuthHandler(conn)

	r.GET("/health_check", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	r.POST("/signup", authHandler.Signup)
	r.POST("/login", authHandler.Login)

	return r
}
