package main

import (
	"context"
	"log"
	"os"

	"github.com/example/event_driven_engine/backend/internal/api"
	"github.com/example/event_driven_engine/backend/internal/api/handler"
	"github.com/example/event_driven_engine/backend/internal/config"
	"github.com/example/event_driven_engine/backend/internal/llm"
	"github.com/example/event_driven_engine/backend/internal/repository/postgres"
	"github.com/example/event_driven_engine/backend/internal/service"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Set Gin mode
	gin.SetMode(cfg.Server.Mode)

	// Connect to database
	db, err := postgres.NewDB(cfg.Database.DSN())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Create repositories
	eventRepo := postgres.NewEventRepository(db)
	processorRepo := postgres.NewProcessorRepository(db)
	eventLogRepo := postgres.NewEventLogRepository(db)
	settingsRepo := postgres.NewSettingsRepository(db)

	// Get LLM settings from database or use environment
	ctx := context.Background()
	apiKey := cfg.LLM.APIKey
	model := cfg.LLM.Model

	if savedAPIKey, err := settingsRepo.Get(ctx, "llm_api_key"); err == nil && savedAPIKey != "" {
		apiKey = savedAPIKey
	}
	if savedModel, err := settingsRepo.Get(ctx, "llm_model"); err == nil && savedModel != "" {
		model = savedModel
	}

	// Create LLM provider
	llmProvider := llm.NewOpenAIProvider(apiKey, model)

	// Create services
	eventService := service.NewEventService(eventRepo, eventLogRepo)
	processorService := service.NewProcessorService(processorRepo)
	classificationService := service.NewClassificationService(llmProvider, processorRepo, settingsRepo)
	toolExecutor := service.NewToolExecutor(nil) // Allow all commands for MVP
	processorRuntime := service.NewProcessorRuntime(llmProvider, processorRepo, toolExecutor)

	// Create handlers
	eventHandler := handler.NewEventHandler(eventService, classificationService, processorRuntime)
	processorHandler := handler.NewProcessorHandler(processorService)
	settingsHandler := handler.NewSettingsHandler(settingsRepo, llmProvider, classificationService, processorRuntime)

	// Create router
	router := api.NewRouter(eventHandler, processorHandler, settingsHandler)

	// Setup Gin engine
	engine := gin.Default()
	router.SetupRoutes(engine)

	// Start server
	port := cfg.Server.Port
	if port == "" {
		port = "8080"
	}
	log.Printf("Starting server on port %s", port)
	if err := engine.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
		os.Exit(1)
	}
}
