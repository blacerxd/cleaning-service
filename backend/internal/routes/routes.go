package routes

import (
	"github.com/blacerxd/cleaning-service/internal/executor"
	"github.com/blacerxd/cleaning-service/middlewares"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, executorHandler *executor.Handler, secret string) {
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})
	api := r.Group("/api")
	api.Use(middlewares.AuthMiddleware(secret))

	api.GET("/executors", middlewares.RequireRole("user"), executorHandler.GetAll)
	api.GET("/executors/:id", middlewares.RequireRole("user"), executorHandler.GetByID)

}
