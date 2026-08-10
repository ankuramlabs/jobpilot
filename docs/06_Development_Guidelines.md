# JobPilot --- Development Guidelines

## Engineering Principles

-   Keep the MVP simple.
-   Prefer server-rendered HTML.
-   Use HTMX before adding custom JavaScript.
-   Use Alpine.js only when stateful client interaction is genuinely
    useful.
-   Keep components small and reusable.
-   Avoid premature microservices.
-   Avoid unnecessary frontend frameworks.
-   Keep provider integrations behind interfaces.
-   Make all background work observable and retryable.

## UI Principles

-   Professional, restrained and information-dense.
-   Excellent typography and spacing.
-   Minimal visual noise.
-   Responsive.
-   Keyboard accessible where practical.
-   Lucide icons instead of ad-hoc SVGs.
-   Consistent status/priority patterns.

## Git Workflow

-   main = stable
-   dev = integration
-   feature/\* = focused work
-   Small commits.
-   Clear commit messages.
-   Pull requests for meaningful changes.

## Testing

-   Unit tests for matching/scoring.
-   Parser tests using representative job descriptions.
-   Provider adapter tests with mocks.
-   Integration tests for PocketBase workflows.
-   End-to-end tests for critical user flows.

## Observability

Log: - ingestion attempts - parsing failures - AI provider failures - AI
operation latency - job deduplication - application state changes -
scheduled task outcomes

Do not log secrets or sensitive document contents unnecessarily.

## Security

-   Validate all external input.
-   Sanitize rendered content.
-   Protect authentication/session flows.
-   Encrypt transport.
-   Back up PocketBase.
-   Rotate API keys.
-   Keep user data exportable/deletable.

## AI Safety

AI output is advisory. User-facing claims about career history must be
grounded in stored evidence. Never silently fabricate missing
information.
