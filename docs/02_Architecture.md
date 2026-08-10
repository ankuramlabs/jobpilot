# JobPilot --- Technical Architecture

## Architecture Style

Modular monolith for MVP.

## Technology Stack

  Layer                 Technology
  --------------------- --------------------------------
  UI                    HTMX
  CSS                   TailwindCSS
  Icons                 Lucide Icons
  Client JS             Vanilla JS
  Enhancement           Alpine.js only where necessary
  Backend               Go
  Database/Auth/Files   PocketBase
  AI                    Provider abstraction
  Containers            Docker
  Edge                  Cloudflare
  Source Control        GitHub

## Logical Architecture

Cloudflare → JobPilot application → PocketBase → AI Gateway → Job
Sources

## Backend Modules

-   web
-   jobs
-   career
-   matching
-   ai
-   resumes
-   applications
-   notifications
-   integrations
-   scheduler
-   audit

## AI Gateway

Interface concept:

-   AnalyzeJob
-   MatchCandidate
-   SummarizeProfile
-   GenerateResume
-   GenerateCoverLetter
-   GenerateOutreach
-   PrepareInterview

Providers: - OpenAI - Z.AI - Gemini - Ollama/local models

## Job Source Strategy

Preferred sources: - Public job APIs - RSS/Atom feeds - Company career
pages where permitted - ATS feeds/pages such as Greenhouse, Lever,
Workable and Ashby where permitted - Email job alerts - User-supplied
URLs

LinkedIn is an input source only through permitted/user-controlled
mechanisms. Do not implement unauthorized scraping, login automation, or
automated account actions.

## Deployment

### Development

WSL2 → Docker → JobPilot + PocketBase

### Initial Production

Cloudflare DNS/TLS/WAF → VPS → Docker → JobPilot + PocketBase.

Cloudflare Pages can be introduced later if the frontend is separated
from the backend. PocketBase requires a persistent server/container
runtime.

## Security

-   Secrets only through environment variables/secret storage.
-   HTTPS everywhere in production.
-   Least-privilege access.
-   Application audit trail.
-   Regular PocketBase backups.
-   Separate development and production credentials.
