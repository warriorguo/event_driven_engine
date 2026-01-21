export interface ClassifierSpec {
  spec: string;
}

export interface LLMSettings {
  provider: string;
  model: string;
  has_api_key: boolean;
  connected?: boolean;
}

export interface LLMSettingsRequest {
  provider: string;
  api_key?: string;
  model: string;
}

export interface TestLLMResponse {
  success: boolean;
  message: string;
}
