package dto

import (
	"time"

	"github.com/example/event_driven_engine/backend/internal/domain"
)

// CreateProcessorRequest represents the request to create a processor
type CreateProcessorRequest struct {
	Name   string        `json:"name" binding:"required,min=1,max=50"`
	SpecMD string        `json:"spec_md" binding:"required"`
	Tools  []domain.Tool `json:"tools"`
}

// UpdateProcessorRequest represents the request to update a processor
type UpdateProcessorRequest struct {
	SpecMD  *string       `json:"spec_md,omitempty"`
	Tools   []domain.Tool `json:"tools,omitempty"`
	Enabled *bool         `json:"enabled,omitempty"`
}

// ProcessorResponse represents the response for a processor
type ProcessorResponse struct {
	Name      string        `json:"name"`
	SpecMD    string        `json:"spec_md"`
	Tools     []domain.Tool `json:"tools"`
	Enabled   bool          `json:"enabled"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// ToProcessorResponse converts a domain processor to a response
func ToProcessorResponse(processor *domain.Processor) *ProcessorResponse {
	return &ProcessorResponse{
		Name:      processor.Name,
		SpecMD:    processor.SpecMD,
		Tools:     processor.Tools,
		Enabled:   processor.Enabled,
		CreatedAt: processor.CreatedAt,
		UpdatedAt: processor.UpdatedAt,
	}
}
