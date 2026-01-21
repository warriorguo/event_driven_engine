package handler

import (
	"net/http"

	"github.com/example/event_driven_engine/backend/internal/api/dto"
	"github.com/example/event_driven_engine/backend/internal/api/middleware"
	"github.com/example/event_driven_engine/backend/internal/llm"
	"github.com/example/event_driven_engine/backend/internal/repository"
	"github.com/example/event_driven_engine/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// SettingsHandler handles settings-related HTTP requests
type SettingsHandler struct {
	settingsRepo          repository.SettingsRepository
	llmProvider           *llm.OpenAIProvider
	classificationService *service.ClassificationService
	processorRuntime      *service.ProcessorRuntime
}

// NewSettingsHandler creates a new SettingsHandler
func NewSettingsHandler(
	settingsRepo repository.SettingsRepository,
	llmProvider *llm.OpenAIProvider,
	classificationService *service.ClassificationService,
	processorRuntime *service.ProcessorRuntime,
) *SettingsHandler {
	return &SettingsHandler{
		settingsRepo:          settingsRepo,
		llmProvider:           llmProvider,
		classificationService: classificationService,
		processorRuntime:      processorRuntime,
	}
}

// GetClassifierSpec godoc
// @Summary Get classifier spec
// @Description Get the classifier specification
// @Tags settings
// @Accept json
// @Produce json
// @Success 200 {object} dto.ClassifierSpecResponse
// @Router /api/v1/settings/classifier-spec [get]
func (h *SettingsHandler) GetClassifierSpec(c *gin.Context) {
	spec, err := h.settingsRepo.Get(c.Request.Context(), "classifier_spec")
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	c.JSON(http.StatusOK, dto.ClassifierSpecResponse{Spec: spec})
}

// UpdateClassifierSpec godoc
// @Summary Update classifier spec
// @Description Update the classifier specification
// @Tags settings
// @Accept json
// @Produce json
// @Param spec body dto.ClassifierSpecRequest true "Classifier spec"
// @Success 200 {object} dto.ClassifierSpecResponse
// @Router /api/v1/settings/classifier-spec [put]
func (h *SettingsHandler) UpdateClassifierSpec(c *gin.Context) {
	var req dto.ClassifierSpecRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondBadRequest(c, err.Error())
		return
	}

	if err := h.settingsRepo.Set(c.Request.Context(), "classifier_spec", req.Spec); err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	c.JSON(http.StatusOK, dto.ClassifierSpecResponse{Spec: req.Spec})
}

// GetLLMSettings godoc
// @Summary Get LLM settings
// @Description Get the LLM provider settings
// @Tags settings
// @Accept json
// @Produce json
// @Success 200 {object} dto.LLMSettingsResponse
// @Router /api/v1/settings/llm [get]
func (h *SettingsHandler) GetLLMSettings(c *gin.Context) {
	provider, _ := h.settingsRepo.Get(c.Request.Context(), "llm_provider")
	model, _ := h.settingsRepo.Get(c.Request.Context(), "llm_model")
	apiKey, _ := h.settingsRepo.Get(c.Request.Context(), "llm_api_key")

	c.JSON(http.StatusOK, dto.LLMSettingsResponse{
		Provider:  provider,
		Model:     model,
		HasAPIKey: apiKey != "",
		Connected: false, // Will be set by test
	})
}

// UpdateLLMSettings godoc
// @Summary Update LLM settings
// @Description Update the LLM provider settings
// @Tags settings
// @Accept json
// @Produce json
// @Param settings body dto.LLMSettingsRequest true "LLM settings"
// @Success 200 {object} dto.LLMSettingsResponse
// @Router /api/v1/settings/llm [put]
func (h *SettingsHandler) UpdateLLMSettings(c *gin.Context) {
	var req dto.LLMSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondBadRequest(c, err.Error())
		return
	}

	// Save settings
	if err := h.settingsRepo.Set(c.Request.Context(), "llm_provider", req.Provider); err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}
	if err := h.settingsRepo.Set(c.Request.Context(), "llm_model", req.Model); err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}
	if req.APIKey != "" {
		if err := h.settingsRepo.Set(c.Request.Context(), "llm_api_key", req.APIKey); err != nil {
			middleware.RespondInternalError(c, err.Error())
			return
		}
	}

	// Update the LLM provider if API key provided
	if req.APIKey != "" {
		h.llmProvider.UpdateConfig(req.APIKey, req.Model)
	} else {
		h.llmProvider.UpdateConfig("", req.Model)
	}

	c.JSON(http.StatusOK, dto.LLMSettingsResponse{
		Provider:  req.Provider,
		Model:     req.Model,
		HasAPIKey: req.APIKey != "",
	})
}

// TestLLM godoc
// @Summary Test LLM connection
// @Description Test the LLM provider connection
// @Tags settings
// @Accept json
// @Produce json
// @Success 200 {object} dto.TestLLMResponse
// @Router /api/v1/settings/llm/test [post]
func (h *SettingsHandler) TestLLM(c *gin.Context) {
	err := h.llmProvider.TestConnection(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusOK, dto.TestLLMResponse{
			Success: false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.TestLLMResponse{
		Success: true,
		Message: "Connection successful",
	})
}
