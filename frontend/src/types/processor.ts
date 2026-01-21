export type ToolType = 'shell';

export interface Tool {
  type: ToolType;
  name: string;
  description: string;
  command?: string;
  timeout_seconds?: number;
}

export interface Processor {
  name: string;
  spec_md: string;
  tools: Tool[];
  enabled: boolean;
  created_at: string;
  updated_at: string;
}

export interface CreateProcessorRequest {
  name: string;
  spec_md: string;
  tools?: Tool[];
}

export interface UpdateProcessorRequest {
  spec_md?: string;
  tools?: Tool[];
  enabled?: boolean;
}
