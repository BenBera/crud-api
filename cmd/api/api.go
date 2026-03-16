package main

import (
	"database/sql"
	"net/http"

	"github.com/BenBera/crud-api/internal/handler"
	"github.com/BenBera/crud-api/internal/repository"
	"github.com/BenBera/crud-api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/BenBera/crud-api/docs"
)

func SetupRouter(db *sql.DB, rdb *redis.Client) *gin.Engine {
	r := gin.Default()

	// Swagger route
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Initialize domain components
	productRepo := repository.NewRepository(db, rdb)
	productSvc := service.NewService(productRepo)
	productHandler := handler.NewHandler(productSvc)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "OK"})
	})

	// Register routes
	productHandler.RegisterRoutes(r)

	return r
}