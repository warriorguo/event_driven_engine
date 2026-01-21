export type EventStatus =
  | 'NEW'
  | 'CLASSIFIED'
  | 'PROCESSING'
  | 'WAITING'
  | 'PROCESSED'
  | 'REOPENED';

export interface ProcessorScore {
  name: string;
  score: number;
  reason: string;
}

export interface Event {
  id: string;
  title: string;
  content_md: string;
  priority: number;
  status: EventStatus;
  current_processor?: string;
  candidate_processors: ProcessorScore[];
  created_at: string;
  updated_at: string;
}

export interface EventListResponse {
  events: Event[];
  total: number;
}

export interface CreateEventRequest {
  title: string;
  content_md: string;
  priority: number;
}

export interface UpdateEventRequest {
  title?: string;
  content_md?: string;
  priority?: number;
}
