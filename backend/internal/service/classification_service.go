package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/example/event_driven_engine/backend/internal/domain"
	"github.com/example/event_driven_engine/backend/internal/llm"
	"github.com/example/event_driven_engine/backend/internal/repository"
)

// ClassificationResult represents the result of event classification
type ClassificationResult struct {
	Candidates         []domain.ProcessorScore `json:"candidates"`
	RequiresConfirmation bool                  `json:"requires_confirmation"`
	AutoSelectedName   string                  `json:"auto_selected_name,omitempty"`
}

// ClassificationService handles event classification using LLM
type ClassificationService struct {
	llmProvider   llm.Provider
	processorRepo repository.ProcessorRepository
	settingsRepo  repository.SettingsRepository
}

// NewClassificationService creates a new ClassificationService
func NewClassificationService(
	llmProvider llm.Provider,
	processorRepo repository.ProcessorRepository,
	settingsRepo repository.SettingsRepository,
) *ClassificationService {
	return &ClassificationService{
		llmProvider:   llmProvider,
		processorRepo: processorRepo,
		settingsRepo:  settingsRepo,
	}
}

// Classify classifies an event and returns candidate processors
func (s *ClassificationService) Classify(ctx context.Context, event *domain.Event) (*ClassificationResult, error) {
	// Get enabled processors
	processors, err := s.processorRepo.List(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("failed to get processors: %w", err)
	}

	if len(processors) == 0 {
		return &ClassificationResult{
			Candidates:         []domain.ProcessorScore{},
			RequiresConfirmation: false,
		}, nil
	}

	// Get classifier spec template
	specTemplate, err := s.settingsRepo.Get(ctx, "classifier_spec")
	if err != nil {
		return nil, fmt.Errorf("failed to get classifier spec: %w", err)
	}

	// Build processor list for the prompt
	var processorList strings.Builder
	for _, p := range processors {
		processorList.WriteString(fmt.Sprintf("- **%s**: %s\n", p.Name, getFirstLine(p.SpecMD)))
	}

	// Replace template placeholder
	systemPrompt := strings.Replace(specTemplate, "{{processors}}", processorList.String(), 1)

	// Build user message
	userMessage := fmt.Sprintf("# Event to classify\n\n**Title:** %s\n\n**Content:**\n%s\n\n**Priority:** %d",
		event.Title, event.ContentMD, event.Priority)

	// Call LLM
	resp, err := s.llmProvider.Complete(ctx, &llm.CompletionRequest{
		Messages: []llm.Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userMessage},
		},
		Temperature: 0.3,
		MaxTokens:   500,
	})
	if err != nil {
		return nil, fmt.Errorf("LLM classification failed: %w", err)
	}

	// Parse response
	candidates, err := parseClassificationResponse(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse classification response: %w", err)
	}

	// Determine if confirmation is required
	result := &ClassificationResult{
		Candidates: candidates,
	}

	if len(candidates) == 0 {
		result.RequiresConfirmation = true
	} else if len(candidates) == 1 && candidates[0].Score >= 0.8 {
		// Auto-select if single high-confidence candidate
		result.RequiresConfirmation = false
		result.AutoSelectedName = candidates[0].Name
	} else {
		// Multiple candidates or low confidence requires confirmation
		result.RequiresConfirmation = true
	}

	return result, nil
}

// classificationResponse represents the expected LLM response format
type classificationResponse struct {
	Candidates []domain.ProcessorScore `json:"candidates"`
}

func parseClassificationResponse(content string) ([]domain.ProcessorScore, error) {
	// Try to extract JSON from the response
	content = strings.TrimSpace(content)

	// Find JSON block if wrapped in markdown code fence
	if strings.Contains(content, "```json") {
		start := strings.Index(content, "```json") + 7
		end := strings.LastIndex(content, "```")
		if end > start {
			content = strings.TrimSpace(content[start:end])
		}
	} else if strings.Contains(content, "```") {
		start := strings.Index(content, "```") + 3
		end := strings.LastIndex(content, "```")
		if end > start {
			content = strings.TrimSpace(content[start:end])
		}
	}

	var resp classificationResponse
	if err := json.Unmarshal([]byte(content), &resp); err != nil {
		return nil, fmt.Errorf("invalid JSON response: %w", err)
	}

	return resp.Candidates, nil
}

func getFirstLine(content string) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip markdown headers
		if strings.HasPrefix(line, "#") {
			line = strings.TrimLeft(line, "# ")
		}
		if line != "" {
			if len(line) > 100 {
				return line[:100] + "..."
			}
			return line
		}
	}
	return ""
}

// UpdateProvider updates the LLM provider
func (s *ClassificationService) UpdateProvider(provider llm.Provider) {
	s.llmProvider = provider
}
