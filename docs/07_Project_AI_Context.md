# JobPilot --- AI Coding Context

## Project

JobPilot --- Personal AI Career Intelligence and Job Application
Platform.

## Objective

Build a personal-first MVP that discovers relevant jobs, analyzes them,
matches them against the user's career profile, generates tailored
application materials and tracks applications.

## Stack

-   Go
-   HTMX
-   TailwindCSS
-   Lucide Icons
-   Vanilla JS
-   Alpine.js only where required
-   PocketBase
-   Docker
-   Cloudflare
-   GitHub

## AI Providers

Provider abstraction supporting: - OpenAI / ChatGPT - Z.AI - Gemini -
Ollama/open-source models

## Architecture

Modular monolith.

## Important Constraints

-   Do not use React/Next.js for the MVP.
-   Do not introduce a frontend SPA.
-   Do not introduce microservices unless a concrete requirement
    appears.
-   Do not hard-code a single AI provider.
-   Do not fabricate candidate experience.
-   Do not implement unauthorized LinkedIn scraping or account
    automation.
-   Keep external consequential actions behind explicit human approval.

## Coding Preference

Prefer: - idiomatic Go - small packages - clear interfaces - server-side
rendering - progressive enhancement - simple HTTP handlers - explicit
error handling - configuration through environment variables

## Current Development Order

1.  Project foundation
2.  PocketBase schema
3.  Career profile
4.  Job ingestion
5.  Job analysis
6.  Matching
7.  Application tracker
8.  Resume generation
9.  Outreach drafting
10. Daily intelligence

## Product North Star

JobPilot should help the user spend less time searching and more time
applying to opportunities that are genuinely worth pursuing.
