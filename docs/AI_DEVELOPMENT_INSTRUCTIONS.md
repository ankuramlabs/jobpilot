# JobPilot --- AI Development Instructions v1.0

> **Primary implementation instruction for Z.ai and other AI coding
> agents.**
>
> This file is the implementation source of truth for the JobPilot MVP.
> Read this file before making code changes. Supporting documents in
> `/docs` provide additional detail.

------------------------------------------------------------------------

# 1. Project Identity

**Product:** JobPilot

**Purpose:** Personal AI-powered Career Intelligence and Job Application
platform.

JobPilot helps a user:

1.  Discover relevant employment opportunities.
2.  Normalize and organize job information.
3.  Analyze job requirements using AI.
4.  Compare jobs against an authoritative career profile.
5.  Produce explainable fit scores.
6.  Shortlist worthwhile opportunities.
7.  Generate tailored resumes and application material.
8.  Track applications and follow-ups.
9.  Learn from application outcomes.

## Product North Star

> Help the user spend less time searching and more time applying to
> opportunities that are genuinely worth pursuing.

------------------------------------------------------------------------

# 2. MVP Philosophy

Build **personal-first, useful-first**.

Do not attempt to build a generalized commercial SaaS platform during
MVP.

The first release must solve the user's own job-search workflow
reliably.

### MVP success

A user should be able to:

``` text
Career Profile
      ↓
Import Job
      ↓
Analyze Job
      ↓
Calculate Fit
      ↓
Shortlist
      ↓
Generate Application Material
      ↓
Track Application
      ↓
Follow Up
```

The application should become useful before advanced automation is
added.

------------------------------------------------------------------------

# 3. Technology Stack --- LOCKED FOR MVP

Use these technologies unless a documented technical blocker makes one
impossible.

  Layer                     Technology
  ------------------------- ------------------------------------
  Backend                   **Go**
  UI                        **HTMX**
  CSS                       **TailwindCSS**
  Icons                     **Lucide Icons**
  JavaScript                **Vanilla JS**
  Progressive enhancement   **Alpine.js only where necessary**
  Database/Auth/Files       **PocketBase**
  Containers                **Docker**
  Edge/DNS/TLS              **Cloudflare**
  Source control            **GitHub**

## Do NOT introduce

Unless explicitly approved:

-   React
-   Next.js
-   Vue
-   Angular
-   Svelte
-   SPA architecture
-   Node.js backend
-   Python backend
-   Django
-   FastAPI
-   Kubernetes
-   Microservices
-   GraphQL
-   Redis
-   Kafka
-   Elasticsearch
-   Vector database
-   Supabase

The MVP should remain small and understandable.

------------------------------------------------------------------------

# 4. Architecture

Use a **modular monolith**.

``` text
                         ┌──────────────────┐
                         │    Cloudflare    │
                         │ DNS / TLS / WAF  │
                         └────────┬─────────┘
                                  │
                         ┌────────▼─────────┐
                         │    JobPilot      │
                         │      Go          │
                         │                  │
                         │ Web / HTMX       │
                         │ Jobs             │
                         │ Matching         │
                         │ AI               │
                         │ Applications     │
                         │ Documents        │
                         │ Scheduler        │
                         └───────┬──────────┘
                                 │
                  ┌──────────────┼───────────────┐
                  │              │               │
          ┌───────▼──────┐ ┌─────▼──────┐ ┌─────▼─────┐
          │  PocketBase  │ │ AI Gateway │ │ Job Source │
          │              │ │            │ │ Adapters   │
          │ Auth         │ │ OpenAI     │ │ RSS        │
          │ Database     │ │ Z.AI       │ │ APIs       │
          │ Files        │ │ Gemini     │ │ Career     │
          └──────────────┘ │ Ollama     │ │ sites      │
                           └────────────┘ └────────────┘
```

Do not split these modules into independent services during MVP.

------------------------------------------------------------------------

# 5. Repository Structure

Use a clear structure similar to:

``` text
jobpilot/
│
├── cmd/
│   └── jobpilot/
│       └── main.go
│
├── internal/
│   ├── web/
│   ├── jobs/
│   ├── career/
│   ├── matching/
│   ├── ai/
│   ├── applications/
│   ├── documents/
│   ├── notifications/
│   ├── scheduler/
│   ├── audit/
│   └── config/
│
├── templates/
│   ├── layouts/
│   ├── components/
│   ├── dashboard/
│   ├── jobs/
│   ├── career/
│   ├── applications/
│   └── settings/
│
├── static/
│   ├── css/
│   ├── js/
│   └── icons/
│
├── pb/
│   ├── migrations/
│   └── hooks/
│
├── scripts/
│
├── docs/
│
├── Dockerfile
├── compose.yaml
├── go.mod
├── go.sum
├── README.md
└── AI_DEVELOPMENT_INSTRUCTIONS.md
```

Adjust structure only when there is a concrete reason.

------------------------------------------------------------------------

# 6. Backend Rules

Write idiomatic Go.

Prefer:

-   small packages
-   explicit interfaces
-   explicit error handling
-   dependency injection
-   context.Context
-   structured logging
-   testable functions
-   simple HTTP handlers
-   server-side rendering

Avoid:

-   unnecessary abstractions
-   giant packages
-   global mutable state
-   hidden side effects
-   magic configuration
-   excessive reflection
-   premature generic frameworks

Business logic must not be embedded directly inside HTML templates.

------------------------------------------------------------------------

# 7. UI Architecture

Use **server-rendered HTML as the default**.

HTMX handles:

-   partial updates
-   forms
-   filtering
-   sorting
-   modals
-   status updates
-   inline editing
-   pagination

Vanilla JavaScript handles small browser behaviors.

Use Alpine.js only for interactions where HTMX + normal HTML becomes
unnecessarily awkward, such as:

-   dropdown state
-   simple tabs
-   local component state
-   keyboard interactions
-   lightweight UI state

Do not create a client-side application.

------------------------------------------------------------------------

# 8. UI/UX Principles

JobPilot should look like a serious professional operations tool.

Design characteristics:

-   clean
-   restrained
-   professional
-   information-dense
-   excellent spacing
-   strong typography
-   accessible
-   responsive
-   minimal decorative graphics

Avoid:

-   excessive gradients
-   oversized hero sections
-   unnecessary animations
-   flashy dashboards
-   excessive cards
-   visual clutter

Use Lucide icons consistently.

Status and priority should have consistent visual treatment.

------------------------------------------------------------------------

# 9. PocketBase Rules

PocketBase is the MVP persistence/auth/file layer.

Business logic belongs in Go.

Do not make the application dependent on complex PocketBase hooks for
core behavior.

## Required collections

-   users/auth
-   career_profiles
-   experiences
-   skills
-   projects
-   job_sources
-   jobs
-   job_analyses
-   applications
-   documents
-   contacts
-   follow_ups
-   ai_runs
-   audit_events

Refer to `/docs/03_Data_Model.md` and
`/docs/08_Architecture_Schema_Review.md`.

## Security

Every user-owned record must enforce ownership.

User A must never be able to read or modify User B's:

-   career data
-   applications
-   documents
-   contacts
-   follow-ups
-   AI history

System-owned job-source data may be shared.

------------------------------------------------------------------------

# 10. Job Source Architecture

All sources must implement a common conceptual interface.

``` text
JobSource
├── Name()
├── Fetch()
├── Normalize()
└── Health()
```

Possible sources:

-   RSS/Atom
-   public APIs
-   company career pages where permitted
-   ATS feeds/pages where permitted
-   email job alerts
-   user-supplied URLs
-   manually pasted job descriptions

Do not couple the core job-processing engine to a particular source.

------------------------------------------------------------------------

# 11. LinkedIn Boundary

LinkedIn is an external input source, not the foundation of JobPilot.

Do NOT implement:

-   LinkedIn credential storage
-   automated LinkedIn login
-   browser automation against LinkedIn
-   unauthorized scraping
-   automated connection requests
-   automated LinkedIn messages
-   automated likes/comments
-   automated account activity

Permitted/user-controlled mechanisms may include:

-   user-provided job URLs
-   user-provided job text
-   job alert emails
-   approved APIs/integrations where legitimately available

For LinkedIn outreach, JobPilot may create a draft.

The user sends it manually.

------------------------------------------------------------------------

# 12. AI Architecture

AI must be provider-agnostic.

Conceptual interface:

``` text
AIProvider

AnalyzeJob()
MatchCandidate()
SummarizeProfile()
GenerateResume()
GenerateCoverLetter()
GenerateOutreach()
PrepareInterview()
```

Providers:

``` text
OpenAI
Z.AI
Gemini
Ollama / Local
```

The business layer must not contain provider-specific logic.

Use a provider registry/configuration mechanism.

------------------------------------------------------------------------

# 13. AI Provider Routing

The application should eventually support operation-specific provider
selection.

Example:

``` text
Job classification
    → low-cost/local model

Job analysis
    → Z.AI / Gemini / OpenAI

Final resume generation
    → high-quality model

Private/sensitive analysis
    → local model where practical
```

Do not implement complicated routing until the basic provider interface
works.

------------------------------------------------------------------------

# 14. AI Data Rules

The user's career profile is the authoritative source of truth.

AI must never invent:

-   employers
-   job titles
-   dates
-   years of experience
-   certifications
-   technologies
-   projects
-   achievements
-   metrics
-   responsibilities

If evidence is missing:

``` text
Unknown
```

or:

``` text
Not demonstrated in career profile
```

Do not silently fill the gap.

------------------------------------------------------------------------

# 15. Job Analysis

A job analysis should produce structured information:

``` text
Executive Summary
Fit Score
Responsibilities
Required Skills
Preferred Skills
Seniority
Location
Remote Restrictions
Compensation
Skill Gaps
Risks / Red Flags
Recommendation
Evidence
```

Recommendations:

``` text
Strong Apply
Apply
Review
Low Priority
Do Not Apply
```

The recommendation must be explainable.

------------------------------------------------------------------------

# 16. Matching Engine

Initial weighting:

  Dimension                                Weight
  -------------------------------------- --------
  Technical skill fit                         30%
  Relevant experience                         20%
  Seniority/scope                             15%
  Remote/location compatibility               10%
  Security/compliance/domain relevance        10%
  Compensation compatibility                   5%
  Career value                                10%

Do not present the score as objective truth.

Use:

> **JobPilot Fit Score**

and explain the major contributing factors.

Weights may change later based on actual application outcomes.

------------------------------------------------------------------------

# 17. Resume Generation

The master career profile is the source.

Tailoring may:

-   reorder experience
-   emphasize relevant skills
-   rewrite wording
-   select relevant projects
-   adjust summary
-   remove irrelevant material

Tailoring must NOT:

-   invent experience
-   inflate experience
-   claim production use without evidence
-   insert technologies merely because the job requires them

Generated documents should record:

-   source job
-   career profile version
-   prompt version
-   AI provider
-   model
-   creation time

------------------------------------------------------------------------

# 18. Outreach

Outreach should be:

-   specific
-   concise
-   relevant
-   human-sounding
-   non-spammy
-   evidence-based

Never create false familiarity.

Never claim:

> "I have been following your work for years"

unless the user actually provided that information.

External sending requires explicit user approval.

------------------------------------------------------------------------

# 19. Application Workflow

Use:

``` text
Interesting
   ↓
Shortlisted
   ↓
Preparing
   ↓
Applied
   ↓
Recruiter Contact
   ↓
Interview
   ↓
Offer
   ↓
Closed
```

Users may move backward or skip states when appropriate.

Do not force an overly rigid workflow.

------------------------------------------------------------------------

# 20. Scheduler

The scheduler is part of the Go application for MVP.

Potential tasks:

-   source ingestion
-   job normalization
-   AI analysis
-   daily digest
-   follow-up reminders
-   expired-job cleanup

All scheduled tasks must:

-   be observable
-   record success/failure
-   avoid duplicate execution
-   support retry where appropriate

Do not add Redis just to implement a queue.

------------------------------------------------------------------------

# 21. Error Handling

Errors must be explicit.

User-facing errors should be understandable.

Internal logs should include:

-   operation
-   component
-   error
-   timestamp
-   correlation/request ID where available

Never log:

-   API keys
-   passwords
-   session tokens
-   full private resumes unnecessarily
-   private outreach content unnecessarily

------------------------------------------------------------------------

# 22. Configuration

Use environment variables.

Example categories:

``` text
APP_ENV
APP_PORT
PB_URL
PB_DATA_DIR

OPENAI_API_KEY
ZAI_API_KEY
GEMINI_API_KEY

DEFAULT_AI_PROVIDER
DEFAULT_AI_MODEL

CLOUDFLARE_*
```

Never commit credentials.

Provide `.env.example`.

------------------------------------------------------------------------

# 23. Docker

The MVP must run locally through Docker.

Minimum services:

``` text
jobpilot
pocketbase
```

Do not add infrastructure services unless required.

Persistent data must use volumes.

The application must survive:

``` text
docker compose down
docker compose up
```

without losing PocketBase data.

------------------------------------------------------------------------

# 24. Testing

Minimum testing:

### Unit

-   matching
-   scoring
-   normalization
-   deduplication
-   parsing

### Integration

-   PocketBase operations
-   AI provider abstraction
-   job ingestion

### End-to-end

At minimum:

``` text
Login
→ Career Profile
→ Import Job
→ Analyze
→ Match
→ Shortlist
→ Application
```

Do not claim a feature is complete without validating it.

------------------------------------------------------------------------

# 25. Git Workflow

Branches:

``` text
main
dev
feature/*
fix/*
```

Use small commits.

Example:

``` text
feat: add career profile collection
feat: add job URL importer
feat: add job analysis service
fix: prevent duplicate job ingestion
```

Do not mix unrelated changes in one commit.

------------------------------------------------------------------------

# 26. Kanban Workflow

Use:

``` text
Backlog
Ready
In Progress
Review
Done
Blocked
```

WIP limit:

> 1--2 major tasks at a time.

Before starting a task:

1.  Read its requirements.
2.  Identify dependencies.
3.  Inspect existing implementation.
4.  Make the smallest reasonable change.

After implementation:

1.  Run tests.
2.  Run formatting/linting.
3.  Validate affected workflow.
4.  Review for regressions.
5.  Update documentation if behavior changed.

------------------------------------------------------------------------

# 27. Definition of Done

A task is Done only when:

-   code is implemented
-   code is formatted
-   relevant tests pass
-   no obvious regression exists
-   security implications were considered
-   UI is usable if applicable
-   documentation is updated where necessary
-   Git diff is reviewed

Do not mark work complete merely because code compiles.

------------------------------------------------------------------------

# 28. Development Sequence

Follow this order unless a dependency requires otherwise.

## Phase 1

Project foundation

## Phase 2

PocketBase schema + authentication

## Phase 3

Career profile

## Phase 4

Job ingestion

## Phase 5

AI provider abstraction

## Phase 6

Job analysis

## Phase 7

Matching

## Phase 8

Application CRM

## Phase 9

Resume generation

## Phase 10

Outreach/interview assistance

## Phase 11

Scheduler + daily intelligence

## Phase 12

Analytics and learning loop

------------------------------------------------------------------------

# 29. What NOT to Build Yet

Do not build:

-   SaaS billing
-   multi-tenancy
-   organization accounts
-   team collaboration
-   mobile application
-   browser extension
-   LinkedIn automation
-   autonomous applications
-   vector database
-   RAG infrastructure
-   multi-agent orchestration
-   Kubernetes
-   microservices
-   elaborate analytics
-   complex notification infrastructure

The MVP must prove the workflow first.

------------------------------------------------------------------------

# 30. Decision Discipline

When encountering an architectural decision:

### If it is already specified

Follow the specification.

### If implementation detail is unspecified

Choose the simplest maintainable solution consistent with the
architecture.

### If a choice affects architecture

STOP and report:

``` text
Decision Required

Problem:
Options:
Recommendation:
Impact:
```

Do not silently change major architectural decisions.

Examples requiring escalation:

-   changing database
-   changing frontend framework
-   introducing another runtime
-   introducing microservices
-   introducing a queue infrastructure
-   changing authentication architecture
-   changing AI provider architecture

------------------------------------------------------------------------

# 31. AI Coding-Agent Behavior

When working on JobPilot:

1.  Inspect before editing.
2.  Understand existing code.
3.  Avoid unnecessary rewrites.
4.  Prefer incremental changes.
5.  Preserve working behavior.
6.  Test after meaningful changes.
7.  Do not invent missing requirements.
8.  Do not silently introduce dependencies.
9.  Keep documentation synchronized.
10. Explain architectural changes.

Do not generate an entire application from scratch if a working
implementation already exists.

------------------------------------------------------------------------

# 32. Security Mindset

Treat:

-   career history
-   resumes
-   contact information
-   application history
-   recruiter communications
-   AI prompts/results

as private user data.

Apply least privilege.

Do not expose private records through:

-   predictable URLs
-   unrestricted API endpoints
-   client-side embedded data
-   debug endpoints
-   logs
-   public files

------------------------------------------------------------------------

# 33. Performance

Optimize for simplicity first.

Initial target:

-   fast server-rendered pages
-   minimal JavaScript
-   small HTML responses
-   indexed database queries
-   no unnecessary background infrastructure

Do not optimize prematurely.

Measure before introducing complexity.

------------------------------------------------------------------------

# 34. Documentation

When implementation changes architecture or behavior, update the
appropriate document.

Important documents:

``` text
/docs/01-prd.md
/docs/02-architecture.md
/docs/03-data-model.md
/docs/09-kanban-backlog.md
```

The implementation must not drift silently from the documented
architecture.

------------------------------------------------------------------------

# 35. First Implementation Task

Start with:

> **JP-01-01 --- Repository + Go Application Foundation**

Deliver:

1.  Go module.
2.  Application entry point.
3.  Configuration loader.
4.  HTTP server.
5.  `/health` endpoint.
6.  Basic error handling.
7.  Basic structured logging.
8.  HTML template support.
9.  Static asset support.
10. Initial project README.
11. `.env.example`.
12. Dockerfile.
13. compose.yaml skeleton for JobPilot + PocketBase.

Do not implement jobs, AI or career features in this task.

After completing the task:

-   run tests
-   run the application
-   verify `/health`
-   verify Docker startup
-   inspect the Git diff
-   report exactly what was changed

Then proceed to **JP-01-02** only after the foundation is validated.

------------------------------------------------------------------------

# 36. Final Instruction

JobPilot is intentionally a small, disciplined MVP.

**Favor boring, reliable engineering over fashionable architecture.**

The goal is not to demonstrate how many technologies an AI coding agent
can introduce.

The goal is to build a useful career intelligence system that the user
can actually depend on.

When in doubt:

> **Simplify → preserve architecture → validate → document.**
