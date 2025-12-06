package main

import (
	"github.com/arezooq/open-utils/logger"
	"github.com/gin-gonic/gin"
	"os"
	_ "role-service/docs"
	"role-service/internal/handlers/http"
	"role-service/internal/repositories/postgres"
	"role-service/internal/services"
)

// @title Role Service API
// @version 1.0
// @description This is the Role Service API documentation.
// @BasePath /api/roles
func main() {
	port := os.Getenv("PORT")

	logger := logger.New("role-service")

	// Postgres
	pgDB, err := postgres.InitPostgres()
	if err != nil {
		logger.Fatal("Failed to init postgres: " + err.Error())
	}

	roleRepo := postgres.NewRoleRepository(pgDB, logger)

	roleService := services.NewRoleService(roleRepo, logger)
	roleHandler := http.InitRoleHandler(roleService)

	r := gin.Default()
	roleHandler.RegisterRoutes(r)
	logger.Info("Server started on port " + port)
	r.Run(":" + port)
}
