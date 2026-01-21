package domain

import (
	"time"
)

// ToolType represents the type of tool available to a processor
type ToolType string

const (
	ToolTypeShell ToolType = "shell"
)

// Tool represents a tool that can be used by a processor
type Tool struct {
	Type        ToolType `json:"type"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	// Shell-specific fields
	Command        string `json:"command,omitempty"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty"`
}

// Processor represents a processing unit that handles specific event types
type Processor struct {
	Name      string    `json:"name" db:"name"`
	SpecMD    string    `json:"spec_md" db:"spec_md"`
	Tools     []Tool    `json:"tools" db:"-"`
	Enabled   bool      `json:"enabled" db:"enabled"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// NewProcessor creates a new processor
func NewProcessor(name, specMD string, tools []Tool) *Processor {
	now := time.Now()
	if tools == nil {
		tools = []Tool{}
	}
	return &Processor{
		Name:      name,
		SpecMD:    specMD,
		Tools:     tools,
		Enabled:   true,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
