-- Events table
CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content_md TEXT NOT NULL,
    priority INTEGER NOT NULL CHECK (priority BETWEEN 1 AND 4),
    status VARCHAR(20) NOT NULL DEFAULT 'NEW',
    current_processor VARCHAR(50),
    candidate_processors JSONB DEFAULT '[]',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Processors table
CREATE TABLE IF NOT EXISTS processors (
    name VARCHAR(50) PRIMARY KEY,
    spec_md TEXT NOT NULL,
    tools JSONB NOT NULL DEFAULT '[]',
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Event logs table
CREATE TABLE IF NOT EXISTS event_logs (
    id UUID PRIMARY KEY,
    event_id UUID REFERENCES events(id) ON DELETE CASCADE,
    message_md TEXT NOT NULL,
    source VARCHAR(20) NOT NULL,
    metadata JSONB DEFAULT '{}',
    timestamp TIMESTAMPTZ DEFAULT NOW()
);

-- Settings table (key-value store)
CREATE TABLE IF NOT EXISTS settings (
    key VARCHAR(255) PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes for common queries
CREATE INDEX IF NOT EXISTS idx_events_status ON events(status);
CREATE INDEX IF NOT EXISTS idx_events_priority ON events(priority);
CREATE INDEX IF NOT EXISTS idx_events_current_processor ON events(current_processor);
CREATE INDEX IF NOT EXISTS idx_events_created_at ON events(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_event_logs_event_id ON event_logs(event_id);
CREATE INDEX IF NOT EXISTS idx_event_logs_timestamp ON event_logs(timestamp DESC);

-- Insert default classifier spec
INSERT INTO settings (key, value, updated_at) VALUES (
    'classifier_spec',
    '# Event Classification Specification

You are an event classifier. Given an event with a title and content, determine which processor(s) should handle it.

## Available Processors
{{processors}}

## Instructions
1. Analyze the event title and content
2. Match it to the most appropriate processor(s)
3. Return a JSON array of candidates with confidence scores (0.0-1.0)

## Response Format
```json
{
  "candidates": [
    {"name": "processor_name", "score": 0.95, "reason": "Brief explanation"}
  ]
}
```',
    NOW()
) ON CONFLICT (key) DO NOTHING;

-- Insert default LLM settings
INSERT INTO settings (key, value, updated_at) VALUES (
    'llm_provider',
    'openai',
    NOW()
) ON CONFLICT (key) DO NOTHING;

INSERT INTO settings (key, value, updated_at) VALUES (
    'llm_model',
    'gpt-4o-mini',
    NOW()
) ON CONFLICT (key) DO NOTHING;
