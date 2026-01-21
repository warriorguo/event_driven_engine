package api

import (
	"github.com/example/event_driven_engine/backend/internal/api/handler"
	"github.com/example/event_driven_engine/backend/internal/api/middleware"
	"github.com/gin-gonic/gin"
)

// Router holds all HTTP handlers
type Router struct {
	eventHandler     *handler.EventHandler
	processorHandler *handler.ProcessorHandler
	settingsHandler  *handler.SettingsHandler
}

// NewRouter creates a new Router
func NewRouter(
	eventHandler *handler.EventHandler,
	processorHandler *handler.ProcessorHandler,
	settingsHandler *handler.SettingsHandler,
) *Router {
	return &Router{
		eventHandler:     eventHandler,
		processorHandler: processorHandler,
		settingsHandler:  settingsHandler,
	}
}

// SetupRoutes configures all HTTP routes
func (r *Router) SetupRoutes(engine *gin.Engine) {
	// Middleware
	engine.Use(middleware.CORS())
	engine.Use(middleware.Recovery())
	engine.Use(gin.Logger())

	// Health check
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1
	v1 := engine.Group("/api/v1")
	{
		// Events
		events := v1.Group("/events")
		{
			events.GET("", r.eventHandler.List)
			events.POST("", r.eventHandler.Create)
			events.GET("/:id", r.eventHandler.Get)
			events.PUT("/:id", r.eventHandler.Update)
			events.DELETE("/:id", r.eventHandler.Delete)
			events.GET("/:id/logs", r.eventHandler.GetLogs)

			// Event actions
			events.POST("/:id/classify", r.eventHandler.Classify)
			events.POST("/:id/confirm-processor", r.eventHandler.ConfirmProcessor)
			events.POST("/:id/assign-processor", r.eventHandler.AssignProcessor)
			events.POST("/:id/process", r.eventHandler.Process)
			events.POST("/:id/complete", r.eventHandler.Complete)
			events.POST("/:id/reopen", r.eventHandler.Reopen)
		}

		// Processors
		processors := v1.Group("/processors")
		{
			processors.GET("", r.processorHandler.List)
			processors.POST("", r.processorHandler.Create)
			processors.GET("/:name", r.processorHandler.Get)
			processors.PUT("/:name", r.processorHandler.Update)
			processors.DELETE("/:name", r.processorHandler.Delete)
			processors.POST("/:name/toggle", r.processorHandler.Toggle)
		}

		// Settings
		settings := v1.Group("/settings")
		{
			settings.GET("/classifier-spec", r.settingsHandler.GetClassifierSpec)
			settings.PUT("/classifier-spec", r.settingsHandler.UpdateClassifierSpec)
			settings.GET("/llm", r.settingsHandler.GetLLMSettings)
			settings.PUT("/llm", r.settingsHandler.UpdateLLMSettings)
			settings.POST("/llm/test", r.settingsHandler.TestLLM)
		}
	}
}
