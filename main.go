package main

import (
	"go-jwt-auth/api"
	"go-jwt-auth/config"
	"go-jwt-auth/database"
	"go-jwt-auth/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadConfig()
	database.ConnectDB()
	r := gin.Default()
	r.POST("/register", api.Register)
	r.POST("/login", api.Login)
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	protected.GET("/profile", api.Profile)
	r.Run(":8080")
}
