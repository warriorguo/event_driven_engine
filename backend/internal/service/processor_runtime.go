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

// ProcessingResult represents the result of event processing
type ProcessingResult struct {
	Response     string                 `json:"response"`
	ToolsUsed    []ToolExecutionResult  `json:"tools_used,omitempty"`
	Status       domain.EventStatus     `json:"status"`
	NeedsAction  bool                   `json:"needs_action"`
	NextAction   string                 `json:"next_action,omitempty"`
}

// ProcessorRuntime handles the execution of processors on events
type ProcessorRuntime struct {
	llmProvider   llm.Provider
	processorRepo repository.ProcessorRepository
	toolExecutor  *ToolExecutor
}

// NewProcessorRuntime creates a new ProcessorRuntime
func NewProcessorRuntime(
	llmProvider llm.Provider,
	processorRepo repository.ProcessorRepository,
	toolExecutor *ToolExecutor,
) *ProcessorRuntime {
	return &ProcessorRuntime{
		llmProvider:   llmProvider,
		processorRepo: processorRepo,
		toolExecutor:  toolExecutor,
	}
}

// Process executes the processor for an event
func (r *ProcessorRuntime) Process(ctx context.Context, event *domain.Event, processorName string) (*ProcessingResult, error) {
	// Get processor
	processor, err := r.processorRepo.GetByName(ctx, processorName)
	if err != nil {
		return nil, fmt.Errorf("failed to get processor: %w", err)
	}
	if processor == nil {
		return nil, fmt.Errorf("processor '%s' not found", processorName)
	}
	if !processor.Enabled {
		return nil, fmt.Errorf("processor '%s' is disabled", processorName)
	}

	// Build system prompt from processor spec
	systemPrompt := buildProcessorPrompt(processor)

	// Build user message from event
	userMessage := fmt.Sprintf("# Event to Process\n\n**Title:** %s\n\n**Content:**\n%s\n\n**Priority:** %d",
		event.Title, event.ContentMD, event.Priority)

	// Call LLM
	resp, err := r.llmProvider.Complete(ctx, &llm.CompletionRequest{
		Messages: []llm.Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userMessage},
		},
		Temperature: 0.5,
		MaxTokens:   2000,
	})
	if err != nil {
		return nil, fmt.Errorf("LLM processing failed: %w", err)
	}

	// Parse response to check for tool calls
	result := &ProcessingResult{
		Response:    resp.Content,
		Status:      domain.EventStatusProcessed,
		NeedsAction: false,
	}

	// Check if response contains tool execution requests
	toolCalls := parseToolCalls(resp.Content, processor.Tools)
	if len(toolCalls) > 0 {
		// Execute tools
		for _, tool := range toolCalls {
			execResult := r.toolExecutor.Execute(ctx, tool)
			result.ToolsUsed = append(result.ToolsUsed, *execResult)
		}
	}

	// Check if response indicates waiting status
	if strings.Contains(strings.ToLower(resp.Content), "[waiting]") ||
		strings.Contains(strings.ToLower(resp.Content), "[needs_action]") {
		result.Status = domain.EventStatusWaiting
		result.NeedsAction = true
		result.NextAction = extractNextAction(resp.Content)
	}

	return result, nil
}

func buildProcessorPrompt(processor *domain.Processor) string {
	var sb strings.Builder

	sb.WriteString(processor.SpecMD)
	sb.WriteString("\n\n")

	if len(processor.Tools) > 0 {
		sb.WriteString("## Available Tools\n\n")
		sb.WriteString("You can request tool execution by including the following in your response:\n\n")
		for _, tool := range processor.Tools {
			sb.WriteString(fmt.Sprintf("- **%s**: %s\n", tool.Name, tool.Description))
			if tool.Type == domain.ToolTypeShell {
				sb.WriteString(fmt.Sprintf("  Command: `%s`\n", tool.Command))
			}
		}
		sb.WriteString("\nTo execute a tool, include `[EXECUTE: tool_name]` in your response.\n")
	}

	sb.WriteString("\n## Response Format\n\n")
	sb.WriteString("Provide your response in markdown format.\n")
	sb.WriteString("- If the event is fully processed, end with `[PROCESSED]`\n")
	sb.WriteString("- If user action is needed, include `[WAITING]` and describe what's needed\n")

	return sb.String()
}

func parseToolCalls(content string, availableTools []domain.Tool) []domain.Tool {
	var toolsToExecute []domain.Tool

	for _, tool := range availableTools {
		marker := fmt.Sprintf("[EXECUTE: %s]", tool.Name)
		if strings.Contains(content, marker) {
			toolsToExecute = append(toolsToExecute, tool)
		}
	}

	return toolsToExecute
}

func extractNextAction(content string) string {
	// Look for action description after [WAITING] or [NEEDS_ACTION]
	markers := []string{"[WAITING]", "[NEEDS_ACTION]"}
	for _, marker := range markers {
		idx := strings.Index(strings.ToUpper(content), strings.ToUpper(marker))
		if idx >= 0 {
			remaining := strings.TrimSpace(content[idx+len(marker):])
			// Get the first paragraph or sentence
			lines := strings.Split(remaining, "\n")
			if len(lines) > 0 && lines[0] != "" {
				return lines[0]
			}
		}
	}
	return "User action required"
}

// UpdateProvider updates the LLM provider
func (r *ProcessorRuntime) UpdateProvider(provider llm.Provider) {
	r.llmProvider = provider
}

// ProcessingResponse is used for JSON parsing of LLM structured responses
type ProcessingResponse struct {
	Analysis    string   `json:"analysis"`
	Actions     []string `json:"actions"`
	ToolsToRun  []string `json:"tools_to_run"`
	Status      string   `json:"status"`
	NextActions []string `json:"next_actions"`
}

func tryParseStructuredResponse(content string) *ProcessingResponse {
	content = strings.TrimSpace(content)

	// Try to find JSON in the response
	if strings.Contains(content, "```json") {
		start := strings.Index(content, "```json") + 7
		end := strings.LastIndex(content, "```")
		if end > start {
			content = strings.TrimSpace(content[start:end])
		}
	}

	var resp ProcessingResponse
	if err := json.Unmarshal([]byte(content), &resp); err != nil {
		return nil
	}
	return &resp
}
