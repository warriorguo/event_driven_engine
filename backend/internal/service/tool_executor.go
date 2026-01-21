package service

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/example/event_driven_engine/backend/internal/domain"
)

const (
	defaultTimeout  = 30 // seconds
	maxOutputLength = 10000
)

// ToolExecutionResult represents the result of a tool execution
type ToolExecutionResult struct {
	Tool     string `json:"tool"`
	Success  bool   `json:"success"`
	Output   string `json:"output"`
	Error    string `json:"error,omitempty"`
	Duration int64  `json:"duration_ms"`
}

// ToolExecutor executes processor tools
type ToolExecutor struct {
	// allowedCommands contains prefixes of allowed commands
	// Empty means all commands are allowed (use with caution)
	allowedCommands []string
}

// NewToolExecutor creates a new ToolExecutor
func NewToolExecutor(allowedCommands []string) *ToolExecutor {
	return &ToolExecutor{
		allowedCommands: allowedCommands,
	}
}

// Execute executes a tool and returns the result
func (e *ToolExecutor) Execute(ctx context.Context, tool domain.Tool) *ToolExecutionResult {
	switch tool.Type {
	case domain.ToolTypeShell:
		return e.executeShell(ctx, tool)
	default:
		return &ToolExecutionResult{
			Tool:    tool.Name,
			Success: false,
			Error:   fmt.Sprintf("unknown tool type: %s", tool.Type),
		}
	}
}

func (e *ToolExecutor) executeShell(ctx context.Context, tool domain.Tool) *ToolExecutionResult {
	start := time.Now()
	result := &ToolExecutionResult{
		Tool: tool.Name,
	}

	// Validate command
	if !e.isCommandAllowed(tool.Command) {
		result.Success = false
		result.Error = "command not allowed"
		result.Duration = time.Since(start).Milliseconds()
		return result
	}

	// Set timeout
	timeout := tool.TimeoutSeconds
	if timeout <= 0 {
		timeout = defaultTimeout
	}

	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	// Execute command
	cmd := exec.CommandContext(ctx, "sh", "-c", tool.Command)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	result.Duration = time.Since(start).Milliseconds()

	// Combine stdout and stderr
	output := stdout.String()
	if stderr.Len() > 0 {
		if output != "" {
			output += "\n"
		}
		output += stderr.String()
	}

	// Truncate output if too long
	if len(output) > maxOutputLength {
		output = output[:maxOutputLength] + "\n... (output truncated)"
	}
	result.Output = output

	if err != nil {
		result.Success = false
		if ctx.Err() == context.DeadlineExceeded {
			result.Error = "command timed out"
		} else {
			result.Error = err.Error()
		}
	} else {
		result.Success = true
	}

	return result
}

func (e *ToolExecutor) isCommandAllowed(command string) bool {
	// If no restrictions, allow all
	if len(e.allowedCommands) == 0 {
		return true
	}

	command = strings.TrimSpace(command)
	for _, allowed := range e.allowedCommands {
		if strings.HasPrefix(command, allowed) {
			return true
		}
	}
	return false
}
