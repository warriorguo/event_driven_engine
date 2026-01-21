package dto

// ClassifierSpecRequest represents the request to update classifier spec
type ClassifierSpecRequest struct {
	Spec string `json:"spec" binding:"required"`
}

// ClassifierSpecResponse represents the response for classifier spec
type ClassifierSpecResponse struct {
	Spec string `json:"spec"`
}

// LLMSettingsRequest represents the request to update LLM settings
type LLMSettingsRequest struct {
	Provider string `json:"provider" binding:"required"`
	APIKey   string `json:"api_key,omitempty"`
	Model    string `json:"model" binding:"required"`
}

// LLMSettingsResponse represents the response for LLM settings
type LLMSettingsResponse struct {
	Provider   string `json:"provider"`
	Model      string `json:"model"`
	HasAPIKey  bool   `json:"has_api_key"`
	Connected  bool   `json:"connected"`
}

// TestLLMResponse represents the response for LLM connection test
type TestLLMResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
