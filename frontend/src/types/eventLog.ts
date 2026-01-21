export type LogSource = 'SYSTEM' | 'CLASSIFIER' | 'PROCESSOR' | 'USER' | 'TOOL';

export interface EventLog {
  id: string;
  event_id: string;
  message_md: string;
  source: LogSource;
  metadata: Record<string, unknown>;
  timestamp: string;
}
