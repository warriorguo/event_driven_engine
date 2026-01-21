package handler

import (
	"net/http"

	"github.com/example/event_driven_engine/backend/internal/api/dto"
	"github.com/example/event_driven_engine/backend/internal/api/middleware"
	"github.com/example/event_driven_engine/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// ProcessorHandler handles processor-related HTTP requests
type ProcessorHandler struct {
	processorService *service.ProcessorService
}

// NewProcessorHandler creates a new ProcessorHandler
func NewProcessorHandler(processorService *service.ProcessorService) *ProcessorHandler {
	return &ProcessorHandler{
		processorService: processorService,
	}
}

// List godoc
// @Summary List processors
// @Description Get list of all processors
// @Tags processors
// @Accept json
// @Produce json
// @Param enabled_only query bool false "Filter to only enabled processors"
// @Success 200 {array} dto.ProcessorResponse
// @Router /api/v1/processors [get]
func (h *ProcessorHandler) List(c *gin.Context) {
	enabledOnly := c.Query("enabled_only") == "true"

	processors, err := h.processorService.List(c.Request.Context(), enabledOnly)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	responses := make([]*dto.ProcessorResponse, len(processors))
	for i, p := range processors {
		responses[i] = dto.ToProcessorResponse(p)
	}

	c.JSON(http.StatusOK, responses)
}

// Create godoc
// @Summary Create processor
// @Description Create a new processor
// @Tags processors
// @Accept json
// @Produce json
// @Param processor body dto.CreateProcessorRequest true "Processor to create"
// @Success 201 {object} dto.ProcessorResponse
// @Router /api/v1/processors [post]
func (h *ProcessorHandler) Create(c *gin.Context) {
	var req dto.CreateProcessorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondBadRequest(c, err.Error())
		return
	}

	processor, err := h.processorService.Create(c.Request.Context(), req.Name, req.SpecMD, req.Tools)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	c.JSON(http.StatusCreated, dto.ToProcessorResponse(processor))
}

// Get godoc
// @Summary Get processor
// @Description Get processor by name
// @Tags processors
// @Accept json
// @Produce json
// @Param name path string true "Processor name"
// @Success 200 {object} dto.ProcessorResponse
// @Router /api/v1/processors/{name} [get]
func (h *ProcessorHandler) Get(c *gin.Context) {
	name := c.Param("name")

	processor, err := h.processorService.GetByName(c.Request.Context(), name)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}
	if processor == nil {
		middleware.RespondNotFound(c, "processor not found")
		return
	}

	c.JSON(http.StatusOK, dto.ToProcessorResponse(processor))
}

// Update godoc
// @Summary Update processor
// @Description Update an existing processor
// @Tags processors
// @Accept json
// @Produce json
// @Param name path string true "Processor name"
// @Param processor body dto.UpdateProcessorRequest true "Processor updates"
// @Success 200 {object} dto.ProcessorResponse
// @Router /api/v1/processors/{name} [put]
func (h *ProcessorHandler) Update(c *gin.Context) {
	name := c.Param("name")

	var req dto.UpdateProcessorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondBadRequest(c, err.Error())
		return
	}

	processor, err := h.processorService.Update(c.Request.Context(), name, req.SpecMD, req.Tools, req.Enabled)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	c.JSON(http.StatusOK, dto.ToProcessorResponse(processor))
}

// Delete godoc
// @Summary Delete processor
// @Description Delete a processor
// @Tags processors
// @Accept json
// @Produce json
// @Param name path string true "Processor name"
// @Success 204 "No Content"
// @Router /api/v1/processors/{name} [delete]
func (h *ProcessorHandler) Delete(c *gin.Context) {
	name := c.Param("name")

	if err := h.processorService.Delete(c.Request.Context(), name); err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	c.Status(http.StatusNoContent)
}

// Toggle godoc
// @Summary Toggle processor
// @Description Enable or disable a processor
// @Tags processors
// @Accept json
// @Produce json
// @Param name path string true "Processor name"
// @Success 200 {object} dto.ProcessorResponse
// @Router /api/v1/processors/{name}/toggle [post]
func (h *ProcessorHandler) Toggle(c *gin.Context) {
	name := c.Param("name")

	processor, err := h.processorService.Toggle(c.Request.Context(), name)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	c.JSON(http.StatusOK, dto.ToProcessorResponse(processor))
}
