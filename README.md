# Event-Driven Processing Engine

An LLM-powered event processing system that classifies and processes events through configurable processors.

## Tech Stack

- **Backend**: Go (Gin), PostgreSQL, sqlx
- **Frontend**: React, TypeScript, Vite, Tailwind CSS, Zustand
- **LLM**: OpenAI (with abstracted interface for future providers)

## Features

- Event creation and management with priority levels (P1-P4)
- LLM-based event classification with confidence scoring
- Configurable processors with shell tool execution
- Event state machine (NEW → CLASSIFIED → PROCESSING → PROCESSED)
- Activity logging for audit trails
- Markdown support for event content and processor specs

## Project Structure

```
event_driven_engine/
├── backend/
│   ├── cmd/server/main.go          # Entry point
│   ├── internal/
│   │   ├── config/                 # Configuration
│   │   ├── domain/                 # Domain entities
│   │   ├── repository/postgres/    # Database layer
│   │   ├── service/                # Business logic
│   │   ├── llm/                    # LLM providers
│   │   ├── statemachine/           # Event state machine
│   │   └── api/                    # HTTP handlers & routes
│   └── Makefile
├── frontend/
│   ├── src/
│   │   ├── api/                    # API client
│   │   ├── components/             # React components
│   │   ├── pages/                  # Page components
│   │   ├── store/                  # Zustand stores
│   │   └── types/                  # TypeScript types
│   └── package.json
└── docker/
    └── docker-compose.yml
```

## Quick Start

### Prerequisites

- Go 1.21+
- Node.js 18+
- PostgreSQL 15+

### Database Setup

```bash
# Using Docker
cd docker && docker-compose up -d

# Or connect to existing PostgreSQL and run migrations
psql "host=127.0.0.1 port=5432 user=postgres dbname=appdb" -f backend/internal/repository/postgres/migrations/001_init.sql
```

### Backend

```bash
cd backend

# Set environment variables
export DB_HOST=127.0.0.1
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=your_password
export DB_NAME=appdb
export OPENAI_API_KEY=your_openai_key

# Run
go run ./cmd/server
```

### Frontend

```bash
cd frontend

# Install dependencies
npm install

# Run development server
npm run dev
```

Access the application at http://localhost:3000

## API Endpoints

### Events
- `GET /api/v1/events` - List events
- `POST /api/v1/events` - Create event
- `GET /api/v1/events/:id` - Get event
- `PUT /api/v1/events/:id` - Update event
- `DELETE /api/v1/events/:id` - Delete event
- `GET /api/v1/events/:id/logs` - Get event logs

### Event Actions
- `POST /api/v1/events/:id/classify` - Trigger LLM classification
- `POST /api/v1/events/:id/confirm-processor` - Confirm processor
- `POST /api/v1/events/:id/assign-processor` - Manual assignment
- `POST /api/v1/events/:id/process` - Execute processor
- `POST /api/v1/events/:id/complete` - Mark complete
- `POST /api/v1/events/:id/reopen` - Reopen event

### Processors
- `GET /api/v1/processors` - List processors
- `POST /api/v1/processors` - Create processor
- `PUT /api/v1/processors/:name` - Update processor
- `DELETE /api/v1/processors/:name` - Delete processor
- `POST /api/v1/processors/:name/toggle` - Enable/disable

### Settings
- `GET /api/v1/settings/classifier-spec` - Get classifier spec
- `PUT /api/v1/settings/classifier-spec` - Update classifier spec
- `GET /api/v1/settings/llm` - Get LLM settings
- `PUT /api/v1/settings/llm` - Update LLM settings
- `POST /api/v1/settings/llm/test` - Test LLM connection

## Event State Machine

```
NEW → CLASSIFIED → PROCESSING → PROCESSED
         ↓             ↓            ↓
         └────→ WAITING ←──────────→│
                   ↓                 │
         ←─────────┴─── REOPENED ←───┘
```

## License

MIT
