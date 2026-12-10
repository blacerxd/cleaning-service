package main

import (
	"context"

	"github.com/blacerxd/cleaning-service/internal/config"
	"github.com/blacerxd/cleaning-service/internal/db"
	"github.com/blacerxd/cleaning-service/internal/executor"
	"github.com/gin-gonic/gin"
)

func main() {
	databaseURL, err := config.Load()
	if err != nil {
		panic(err)
	}

	pool, err := db.NewPostgres(context.Background(), databaseURL)
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	r := gin.Default()

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	executorRepository := executor.NewRepository(pool)
	executorService := executor.NewService(executorRepository)
	executorHandler := executor.NewHandler(executorService)

	r.GET("/api/executors", executorHandler.GetAll)
	r.GET("/api/executors/:id", executorHandler.GetByID)
	// r.POST("/api/executors", executorHandler.Create)

	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}
