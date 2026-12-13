package main

import (
	"context"

	"github.com/blacerxd/cleaning-service/internal/config"
	"github.com/blacerxd/cleaning-service/internal/db"
	"github.com/blacerxd/cleaning-service/internal/executor"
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
	routes.SetupRoutes(r, executorHandler, cfg.JWTSecret)

	// r.POST("/api/executors", executorHandler.Create)

	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}
