package main

import (
	"ewallet-api/internal/handler"
	"ewallet-api/internal/repository"
	"ewallet-api/internal/service"
	"ewallet-api/pkg/database"

	"github.com/gin-gonic/gin"
)
func main() {
	db := database.ConnectDB()

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	r := gin.Default()
	api := r.Group("/api")
	{
		api.POST("/register", userHandler.RegisterUser)
	}
	r.Run(":8081")
	

}