package main

import (
	"context"

	"github.com/blacerxd/cleaning-service/internal/auth"
	"github.com/blacerxd/cleaning-service/internal/config"
	"github.com/blacerxd/cleaning-service/internal/customers"
	"github.com/blacerxd/cleaning-service/internal/db"
	"github.com/blacerxd/cleaning-service/internal/executor"
	"github.com/blacerxd/cleaning-service/internal/order"
	"github.com/blacerxd/cleaning-service/internal/register"
	"github.com/blacerxd/cleaning-service/internal/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	pool, err := db.NewPostgres(context.Background(), cfg.DBURL)
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	r := gin.Default()

	executorRepository := executor.NewRepository(pool)
	executorService := executor.NewService(executorRepository)
	executorHandler := executor.NewHandler(executorService)

	customerRepository := customers.NewRepository(pool)
	customerService := customers.NewService(customerRepository)

	orderRepository := order.NewRepository(pool)
	orderService := order.NewService(orderRepository)
	orderHandler := order.NewHandler(orderService, customerService, executorService)

	authRepository := auth.NewRepository(pool)
	authService := auth.NewService(authRepository, cfg.JWTSecret)
	authHandler := auth.NewHandler(authService)

	registerRepository := register.NewRepository(pool)
	registerService := register.NewService(registerRepository)
	registerHandler := register.NewHandler(registerService)

	routes.SetupRoutes(r, executorHandler, orderHandler, authHandler, registerHandler, cfg.JWTSecret)

	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}
