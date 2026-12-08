package main

import (
	"github.com/blacerxd/cleaning-service/internal/executor"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	executorRepository := executor.NewRepository()
	executorService := executor.NewService(executorRepository)
	executorHandler := executor.NewHandler(executorService)

	r.GET("/api/executors", executorHandler.GetAll)
	r.GET("/api/executors/:id", executorHandler.GetById)
	r.POST("/api/executors", executorHandler.Create)

	r.Run(":8080")
}
