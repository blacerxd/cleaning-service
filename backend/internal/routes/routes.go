package routes

import (
	"github.com/blacerxd/cleaning-service/internal/auth"
	"github.com/blacerxd/cleaning-service/internal/executor"
	"github.com/blacerxd/cleaning-service/internal/order"
	"github.com/blacerxd/cleaning-service/internal/register"
	"github.com/blacerxd/cleaning-service/middlewares"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, executorHandler *executor.Handler, orderHandler *order.Handler, authHandler *auth.Handler, registerHandler *register.Handler, secret string) {
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.POST("/api/auth/login", authHandler.Login)
	r.POST("/api/auth/register", registerHandler.Register)
	r.POST("/api/auth/refresh", authHandler.Refresh)

	api := r.Group("/api")
	api.Use(middlewares.AuthMiddleware(secret))

	api.GET("/executors", middlewares.RequireRole("user"), executorHandler.GetAll)
	api.GET("/executors/:id", middlewares.RequireRole("user"), executorHandler.GetByID)

	api.POST("/orders", middlewares.RequireRole("user"), orderHandler.CreateOrder)
	api.GET("/orders", middlewares.RequireRole("user"), orderHandler.GetOrders)
	api.GET("/orders/:id", middlewares.RequireRole("user"), orderHandler.GetOrderByID)
	api.PATCH("/orders/:id", middlewares.RequireRole("user"), orderHandler.UpdateOrderDetails)
	api.DELETE("/orders/:id", middlewares.RequireRole("user"), orderHandler.DeleteOrder)

	api.POST("/orders/:id/assign", middlewares.RequireRole("admin"), orderHandler.AssignExecutor)
	api.PATCH("/orders/:id/status", middlewares.RequireRole("user"), orderHandler.UpdateOrderStatus)
}
