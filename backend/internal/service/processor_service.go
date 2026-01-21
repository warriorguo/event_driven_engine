package service

import (
	"context"
	"fmt"

	"github.com/example/event_driven_engine/backend/internal/domain"
	"github.com/example/event_driven_engine/backend/internal/repository"
)

// ProcessorService handles processor business logic
type ProcessorService struct {
	processorRepo repository.ProcessorRepository
}

// NewProcessorService creates a new ProcessorService
func NewProcessorService(processorRepo repository.ProcessorRepository) *ProcessorService {
	return &ProcessorService{
		processorRepo: processorRepo,
	}
}

// Create creates a new processor
func (s *ProcessorService) Create(ctx context.Context, name, specMD string, tools []domain.Tool) (*domain.Processor, error) {
	// Check if processor already exists
	existing, err := s.processorRepo.GetByName(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing processor: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("processor with name '%s' already exists", name)
	}

	processor := domain.NewProcessor(name, specMD, tools)
	if err := s.processorRepo.Create(ctx, processor); err != nil {
		return nil, fmt.Errorf("failed to create processor: %w", err)
	}

	return processor, nil
}

// GetByName retrieves a processor by name
func (s *ProcessorService) GetByName(ctx context.Context, name string) (*domain.Processor, error) {
	return s.processorRepo.GetByName(ctx, name)
}

// Update updates an existing processor
func (s *ProcessorService) Update(ctx context.Context, name string, specMD *string, tools []domain.Tool, enabled *bool) (*domain.Processor, error) {
	processor, err := s.processorRepo.GetByName(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("failed to get processor: %w", err)
	}
	if processor == nil {
		return nil, fmt.Errorf("processor not found")
	}

	if specMD != nil {
		processor.SpecMD = *specMD
	}
	if tools != nil {
		processor.Tools = tools
	}
	if enabled != nil {
		processor.Enabled = *enabled
	}

	if err := s.processorRepo.Update(ctx, processor); err != nil {
		return nil, fmt.Errorf("failed to update processor: %w", err)
	}

	return processor, nil
}

// Delete deletes a processor
func (s *ProcessorService) Delete(ctx context.Context, name string) error {
	return s.processorRepo.Delete(ctx, name)
}

// List lists all processors
func (s *ProcessorService) List(ctx context.Context, enabledOnly bool) ([]*domain.Processor, error) {
	return s.processorRepo.List(ctx, enabledOnly)
}

// Toggle toggles the enabled state of a processor
func (s *ProcessorService) Toggle(ctx context.Context, name string) (*domain.Processor, error) {
	processor, err := s.processorRepo.GetByName(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("failed to get processor: %w", err)
	}
	if processor == nil {
		return nil, fmt.Errorf("processor not found")
	}

	processor.Enabled = !processor.Enabled
	if err := s.processorRepo.Update(ctx, processor); err != nil {
		return nil, fmt.Errorf("failed to update processor: %w", err)
	}

	return processor, nil
}
