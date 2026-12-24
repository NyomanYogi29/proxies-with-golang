package main

import (
	"backend-dummy/internal/config"
	"backend-dummy/internal/handler"
	"backend-dummy/internal/model"
	"backend-dummy/pkg/database"
	"backend-dummy/pkg/logger"
	"net/http"
)

func main() {
	config.Load()
	logger.InitLogger()
	database.Connect()

	if err := database.DB.AutoMigrate(
		&model.Note{},
	); err != nil {
		logger.Fatal("Failed to run database migration: " + err.Error())
	}

	logger.Info("Database migration completed successfully")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("/echo", handler.Echo)

	port := config.AppConfig.PORT
	server := &http.Server{
		Addr: ":" + port,
		Handler: mux,
	}

	logger.Info("Server is listening on port " + port)
	if err := server.ListenAndServe(); err != nil {
		logger.Fatal("Error starting the server: " + err.Error())
	}

}