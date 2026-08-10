# JobPilot

Personal AI-powered Career Intelligence and Job Application platform.

## Quick Start

### Prerequisites

- Go 1.23+
- Docker and Docker Compose

### Local Development with Docker

1. Copy the example environment file:

   ```bash
   cp .env.example .env
   ```

2. Start the full stack:

   ```bash
   docker compose up --build
   ```

3. Verify the application:

   ```bash
   curl http://localhost:8080/health
   ```

4. Access PocketBase admin at `http://127.0.0.1:8090/_/`.

### Local Development without Docker

1. Install and run [PocketBase](https://pocketbase.io/docs/) locally on port 8090.

2. Set environment variables:

   ```bash
   export APP_ENV=development
   export PB_URL=http://127.0.0.1:8090
   ```

3. Run the application:

   ```bash
   go run ./cmd/jobpilot
   ```

4. Verify:

   ```bash
   curl http://localhost:8080/health
   ```

### Running Tests

```bash
go test ./...
```

## Project Structure

```
jobpilot/
├── cmd/jobpilot/       # Application entry point
├── internal/
├── templates/         # HTML templates
├── static/            # CSS, JS, icons
├── pb/                # PocketBase migrations and hooks
├── docs/              # Product and architecture documentation
├── scripts/
├── Dockerfile
├── compose.yaml
├── go.mod
└── .env.example
```

## MVP Stack

Go + HTMX + TailwindCSS + Lucide Icons + Vanilla JS/Alpine.js +
PocketBase + Docker + Cloudflare.

## AI

Provider-agnostic: OpenAI/ChatGPT, Z.AI, Gemini and open-source/local
models.

## Documentation

See the `docs/` directory for full product, architecture, and development
documentation. Recommended reading order:

1. Project Charter
2. Product Requirements
3. Technical Architecture
4. Data Model
5. AI System Instructions
6. MVP Roadmap
7. Development Guidelines
8. Project AI Context
