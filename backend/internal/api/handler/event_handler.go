package handler

import (
	"net/http"

	"github.com/example/event_driven_engine/backend/internal/api/dto"
	"github.com/example/event_driven_engine/backend/internal/api/middleware"
	"github.com/example/event_driven_engine/backend/internal/domain"
	"github.com/example/event_driven_engine/backend/internal/repository"
	"github.com/example/event_driven_engine/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// EventHandler handles event-related HTTP requests
type EventHandler struct {
	eventService          *service.EventService
	classificationService *service.ClassificationService
	processorRuntime      *service.ProcessorRuntime
}

// NewEventHandler creates a new EventHandler
func NewEventHandler(
	eventService *service.EventService,
	classificationService *service.ClassificationService,
	processorRuntime *service.ProcessorRuntime,
) *EventHandler {
	return &EventHandler{
		eventService:          eventService,
		classificationService: classificationService,
		processorRuntime:      processorRuntime,
	}
}

// List godoc
// @Summary List events
// @Description Get list of events with optional filters
// @Tags events
// @Accept json
// @Produce json
// @Param status query string false "Filter by status"
// @Param processor query string false "Filter by processor"
// @Param priority query int false "Filter by priority"
// @Param limit query int false "Limit results"
// @Param offset query int false "Offset for pagination"
// @Success 200 {object} dto.EventListResponse
// @Router /api/v1/events [get]
func (h *EventHandler) List(c *gin.Context) {
	var filter repository.EventFilter

	if status := c.Query("status"); status != "" {
		s := domain.EventStatus(status)
		filter.Status = &s
	}
	if processor := c.Query("processor"); processor != "" {
		filter.Processor = &processor
	}
	if priority := c.Query("priority"); priority != "" {
		var p int
		if _, err := c.GetQuery("priority"); err {
			p = c.GetInt("priority")
			filter.Priority = &p
		}
	}

	filter.Limit = 50
	filter.Offset = 0

	events, total, err := h.eventService.List(c.Request.Context(), filter)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	c.JSON(http.StatusOK, dto.ToEventListResponse(events, total))
}

// Create godoc
// @Summary Create event
// @Description Create a new event
// @Tags events
// @Accept json
// @Produce json
// @Param event body dto.CreateEventRequest true "Event to create"
// @Success 201 {object} dto.EventResponse
// @Router /api/v1/events [post]
func (h *EventHandler) Create(c *gin.Context) {
	var req dto.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondBadRequest(c, err.Error())
		return
	}

	event, err := h.eventService.Create(c.Request.Context(), req.Title, req.ContentMD, req.Priority)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	c.JSON(http.StatusCreated, dto.ToEventResponse(event))
}

// Get godoc
// @Summary Get event
// @Description Get event by ID
// @Tags events
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Success 200 {object} dto.EventResponse
// @Router /api/v1/events/{id} [get]
func (h *EventHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		middleware.RespondBadRequest(c, "invalid event ID")
		return
	}

	event, err := h.eventService.GetByID(c.Request.Context(), id)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}
	if event == nil {
		middleware.RespondNotFound(c, "event not found")
		return
	}

	c.JSON(http.StatusOK, dto.ToEventResponse(event))
}

// Update godoc
// @Summary Update event
// @Description Update an existing event
// @Tags events
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Param event body dto.UpdateEventRequest true "Event updates"
// @Success 200 {object} dto.EventResponse
// @Router /api/v1/events/{id} [put]
func (h *EventHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		middleware.RespondBadRequest(c, "invalid event ID")
		return
	}

	var req dto.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondBadRequest(c, err.Error())
		return
	}

	event, err := h.eventService.Update(c.Request.Context(), id, req.Title, req.ContentMD, req.Priority)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	c.JSON(http.StatusOK, dto.ToEventResponse(event))
}

// Delete godoc
// @Summary Delete event
// @Description Delete an event
// @Tags events
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Success 204 "No Content"
// @Router /api/v1/events/{id} [delete]
func (h *EventHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		middleware.RespondBadRequest(c, "invalid event ID")
		return
	}

	if err := h.eventService.Delete(c.Request.Context(), id); err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	c.Status(http.StatusNoContent)
}

// GetLogs godoc
// @Summary Get event logs
// @Description Get logs for an event
// @Tags events
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Success 200 {array} dto.EventLogResponse
// @Router /api/v1/events/{id}/logs [get]
func (h *EventHandler) GetLogs(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		middleware.RespondBadRequest(c, "invalid event ID")
		return
	}

	logs, err := h.eventService.GetLogs(c.Request.Context(), id)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	c.JSON(http.StatusOK, dto.ToEventLogListResponse(logs))
}

// Classify godoc
// @Summary Classify event
// @Description Trigger LLM classification for an event
// @Tags events
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Success 200 {object} service.ClassificationResult
// @Router /api/v1/events/{id}/classify [post]
func (h *EventHandler) Classify(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		middleware.RespondBadRequest(c, "invalid event ID")
		return
	}

	event, err := h.eventService.GetByID(c.Request.Context(), id)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}
	if event == nil {
		middleware.RespondNotFound(c, "event not found")
		return
	}

	// Validate state transition
	if !h.eventService.CanTransition(event.Status, domain.EventStatusClassified) {
		middleware.RespondConflict(c, "cannot classify event in current state")
		return
	}

	// Classify the event
	result, err := h.classificationService.Classify(c.Request.Context(), event)
	if err != nil {
		h.eventService.AddLog(c.Request.Context(), event.ID, "Classification failed: "+err.Error(), domain.LogSourceClassifier, nil)
		middleware.RespondInternalError(c, err.Error())
		return
	}

	// Update event with candidates
	if err := h.eventService.SetCandidateProcessors(c.Request.Context(), event, result.Candidates); err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	// If auto-selected, set processor
	if result.AutoSelectedName != "" {
		if err := h.eventService.SetCurrentProcessor(c.Request.Context(), event, result.AutoSelectedName); err != nil {
			middleware.RespondInternalError(c, err.Error())
			return
		}
	}

	// Transition to CLASSIFIED
	logMsg := "Event classified"
	if result.AutoSelectedName != "" {
		logMsg = "Event classified and auto-assigned to processor: " + result.AutoSelectedName
	}
	if err := h.eventService.Transition(c.Request.Context(), event, domain.EventStatusClassified, logMsg); err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	c.JSON(http.StatusOK, result)
}

// ConfirmProcessor godoc
// @Summary Confirm processor
// @Description Confirm a processor from candidates
// @Tags events
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Param request body dto.ConfirmProcessorRequest true "Processor to confirm"
// @Success 200 {object} dto.EventResponse
// @Router /api/v1/events/{id}/confirm-processor [post]
func (h *EventHandler) ConfirmProcessor(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		middleware.RespondBadRequest(c, "invalid event ID")
		return
	}

	var req dto.ConfirmProcessorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondBadRequest(c, err.Error())
		return
	}

	event, err := h.eventService.GetByID(c.Request.Context(), id)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}
	if event == nil {
		middleware.RespondNotFound(c, "event not found")
		return
	}

	// Validate that the processor is in candidates
	found := false
	for _, candidate := range event.CandidateProcessors {
		if candidate.Name == req.ProcessorName {
			found = true
			break
		}
	}
	if !found {
		middleware.RespondBadRequest(c, "processor not in candidates list")
		return
	}

	// Set the processor
	if err := h.eventService.SetCurrentProcessor(c.Request.Context(), event, req.ProcessorName); err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	h.eventService.AddLog(c.Request.Context(), event.ID, "Processor confirmed: "+req.ProcessorName, domain.LogSourceUser, nil)

	// Refresh event
	event, _ = h.eventService.GetByID(c.Request.Context(), id)
	c.JSON(http.StatusOK, dto.ToEventResponse(event))
}

// AssignProcessor godoc
// @Summary Assign processor
// @Description Manually assign a processor (override)
// @Tags events
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Param request body dto.AssignProcessorRequest true "Processor to assign"
// @Success 200 {object} dto.EventResponse
// @Router /api/v1/events/{id}/assign-processor [post]
func (h *EventHandler) AssignProcessor(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		middleware.RespondBadRequest(c, "invalid event ID")
		return
	}

	var req dto.AssignProcessorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RespondBadRequest(c, err.Error())
		return
	}

	event, err := h.eventService.GetByID(c.Request.Context(), id)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}
	if event == nil {
		middleware.RespondNotFound(c, "event not found")
		return
	}

	// Set the processor
	if err := h.eventService.SetCurrentProcessor(c.Request.Context(), event, req.ProcessorName); err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	h.eventService.AddLog(c.Request.Context(), event.ID, "Processor manually assigned: "+req.ProcessorName, domain.LogSourceUser, nil)

	// If not classified yet, transition to classified
	if event.Status == domain.EventStatusNew || event.Status == domain.EventStatusReopened {
		h.eventService.Transition(c.Request.Context(), event, domain.EventStatusClassified, "")
	}

	// Refresh event
	event, _ = h.eventService.GetByID(c.Request.Context(), id)
	c.JSON(http.StatusOK, dto.ToEventResponse(event))
}

// Process godoc
// @Summary Process event
// @Description Execute the assigned processor on the event
// @Tags events
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Success 200 {object} service.ProcessingResult
// @Router /api/v1/events/{id}/process [post]
func (h *EventHandler) Process(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		middleware.RespondBadRequest(c, "invalid event ID")
		return
	}

	event, err := h.eventService.GetByID(c.Request.Context(), id)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}
	if event == nil {
		middleware.RespondNotFound(c, "event not found")
		return
	}

	if event.CurrentProcessor == nil {
		middleware.RespondBadRequest(c, "no processor assigned to event")
		return
	}

	// Validate state transition
	if !h.eventService.CanTransition(event.Status, domain.EventStatusProcessing) {
		middleware.RespondConflict(c, "cannot process event in current state")
		return
	}

	// Transition to PROCESSING
	if err := h.eventService.Transition(c.Request.Context(), event, domain.EventStatusProcessing, "Processing started"); err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	// Execute processor
	result, err := h.processorRuntime.Process(c.Request.Context(), event, *event.CurrentProcessor)
	if err != nil {
		// Log the error and transition to reopened
		h.eventService.AddLog(c.Request.Context(), event.ID, "Processing failed: "+err.Error(), domain.LogSourceProcessor, nil)
		h.eventService.Transition(c.Request.Context(), event, domain.EventStatusReopened, "Processing failed")
		middleware.RespondInternalError(c, err.Error())
		return
	}

	// Log the response
	h.eventService.AddLog(c.Request.Context(), event.ID, result.Response, domain.LogSourceProcessor, nil)

	// Log tool executions
	for _, toolResult := range result.ToolsUsed {
		metadata := map[string]interface{}{
			"tool":     toolResult.Tool,
			"success":  toolResult.Success,
			"duration": toolResult.Duration,
		}
		h.eventService.AddLog(c.Request.Context(), event.ID, "Tool executed: "+toolResult.Tool+"\n```\n"+toolResult.Output+"\n```", domain.LogSourceTool, metadata)
	}

	// Transition to appropriate status
	if err := h.eventService.Transition(c.Request.Context(), event, result.Status, "Processing completed"); err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	c.JSON(http.StatusOK, result)
}

// Complete godoc
// @Summary Complete event
// @Description Mark event as processed
// @Tags events
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Success 200 {object} dto.EventResponse
// @Router /api/v1/events/{id}/complete [post]
func (h *EventHandler) Complete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		middleware.RespondBadRequest(c, "invalid event ID")
		return
	}

	event, err := h.eventService.GetByID(c.Request.Context(), id)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}
	if event == nil {
		middleware.RespondNotFound(c, "event not found")
		return
	}

	// Validate state transition
	if !h.eventService.CanTransition(event.Status, domain.EventStatusProcessed) {
		middleware.RespondConflict(c, "cannot complete event in current state")
		return
	}

	// Transition to PROCESSED
	if err := h.eventService.Transition(c.Request.Context(), event, domain.EventStatusProcessed, "Event marked as completed"); err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	// Refresh event
	event, _ = h.eventService.GetByID(c.Request.Context(), id)
	c.JSON(http.StatusOK, dto.ToEventResponse(event))
}

// Reopen godoc
// @Summary Reopen event
// @Description Reopen a processed event
// @Tags events
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Success 200 {object} dto.EventResponse
// @Router /api/v1/events/{id}/reopen [post]
func (h *EventHandler) Reopen(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		middleware.RespondBadRequest(c, "invalid event ID")
		return
	}

	event, err := h.eventService.GetByID(c.Request.Context(), id)
	if err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}
	if event == nil {
		middleware.RespondNotFound(c, "event not found")
		return
	}

	// Validate state transition
	if !h.eventService.CanTransition(event.Status, domain.EventStatusReopened) {
		middleware.RespondConflict(c, "cannot reopen event in current state")
		return
	}

	// Transition to REOPENED
	if err := h.eventService.Transition(c.Request.Context(), event, domain.EventStatusReopened, "Event reopened"); err != nil {
		middleware.RespondInternalError(c, err.Error())
		return
	}

	// Refresh event
	event, _ = h.eventService.GetByID(c.Request.Context(), id)
	c.JSON(http.StatusOK, dto.ToEventResponse(event))
}
