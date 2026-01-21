export * from './event';
export * from './processor';
export * from './eventLog';
export * from './settings';

export interface ClassificationResult {
  candidates: import('./event').ProcessorScore[];
  requires_confirmation: boolean;
  auto_selected_name?: string;
}

export interface ProcessingResult {
  response: string;
  tools_used?: ToolExecutionResult[];
  status: import('./event').EventStatus;
  needs_action: boolean;
  next_action?: string;
}

export interface ToolExecutionResult {
  tool: string;
  success: boolean;
  output: string;
  error?: string;
  duration_ms: number;
}
