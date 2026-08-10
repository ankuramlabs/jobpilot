# JobPilot --- Kanban Development Backlog v1.0

## Kanban Policy

Columns:

1.  Backlog
2.  Ready
3.  In Progress
4.  Review
5.  Done
6.  Blocked

WIP limit: - 1--2 major development tasks at a time for MVP.

Working style: - Kanban, not sprint-based. - Keep tasks small enough to
complete independently. - Every task needs an acceptance criterion. -
Avoid starting dependent work before its dependency is complete.

------------------------------------------------------------------------

# EPIC JP-01 --- Project Foundation

## JP-01-01 Repository

**Priority:** P0

Create repository structure and initial Go application.

Acceptance: - Application starts locally. - `/health` returns success. -
Git repository initialized. - README explains local setup.

## JP-01-02 Configuration

**Priority:** P0

Implement environment-based configuration.

Acceptance: - Development configuration works. - Secrets are not
committed. - Missing required configuration produces clear errors.

## JP-01-03 Docker Development Environment

**Priority:** P0

Create Docker setup for JobPilot + PocketBase.

Acceptance: - One documented command starts the local environment. -
PocketBase data persists across restart. - JobPilot can communicate with
PocketBase.

## JP-01-04 UI Shell

**Priority:** P0

Create HTMX + Tailwind application shell.

Acceptance: - Responsive layout. - Navigation works. - Lucide icons
integrated. - No SPA framework.

------------------------------------------------------------------------

# EPIC JP-02 --- PocketBase

## JP-02-01 Auth Collection

**Priority:** P0

Configure user authentication.

Acceptance: - Registration/login/logout works. - Unauthenticated users
cannot access private application areas.

## JP-02-02 Career Collections

**Priority:** P0

Create career_profiles, experiences, skills and projects.

Acceptance: - Relationships work. - User ownership rules are enforced.

## JP-02-03 Job Collections

**Priority:** P0

Create job_sources, jobs and job_analyses.

Acceptance: - Jobs can be stored and queried. - Duplicate strategy is
documented.

## JP-02-04 Application Collections

**Priority:** P0

Create applications, documents, contacts and follow_ups.

Acceptance: - Application lifecycle can be represented. - User ownership
is enforced.

## JP-02-05 AI/Audit Collections

**Priority:** P1

Create ai_runs and audit_events.

Acceptance: - AI operations can be tracked. - Business actions can be
audited.

------------------------------------------------------------------------

# EPIC JP-03 --- Career Profile

## JP-03-01 Profile Editor

**Priority:** P0

Create profile management UI.

Acceptance: - User can edit professional summary and preferences. - Data
persists.

## JP-03-02 Experience Manager

**Priority:** P0

CRUD for professional experience.

Acceptance: - Multiple experiences supported. - Ordering supported. -
Evidence field available.

## JP-03-03 Skills Manager

**Priority:** P0

CRUD for skills.

Acceptance: - Category, proficiency and evidence captured.

## JP-03-04 Project Manager

**Priority:** P1

CRUD for projects.

Acceptance: - Projects can be linked to technologies and outcomes.

## JP-03-05 Master Career Profile

**Priority:** P0

Create a consolidated career profile view.

Acceptance: - User can inspect all information that AI may use for
application generation.

------------------------------------------------------------------------

# EPIC JP-04 --- Job Ingestion

## JP-04-01 Manual URL Import

**Priority:** P0

Allow user to paste a public job URL and import its content.

Acceptance: - URL is validated. - Job is normalized. - Duplicate
detection works.

## JP-04-02 Manual Job Text Import

**Priority:** P0

Allow user to paste job description text.

Acceptance: - Job is stored as a source record. - Analysis can be
triggered.

## JP-04-03 RSS/Atom Adapter

**Priority:** P1

Implement generic feed ingestion.

Acceptance: - Feed items become normalized jobs. - Duplicate items are
ignored.

## JP-04-04 Source Adapter Interface

**Priority:** P0

Create common job-source interface.

Acceptance: - New source adapters can be added without changing core job
logic.

## JP-04-05 Job Normalization

**Priority:** P0

Normalize title, company, location, remote status, salary and
description.

Acceptance: - Same logical job can be detected across sources.

------------------------------------------------------------------------

# EPIC JP-05 --- AI Job Intelligence

## JP-05-01 AI Provider Interface

**Priority:** P0

Implement provider abstraction.

Acceptance: - Application code does not depend directly on a specific AI
vendor.

## JP-05-02 OpenAI Adapter

**Priority:** P0

Implement OpenAI provider.

## JP-05-03 Z.AI Adapter

**Priority:** P1

Implement Z.AI provider.

## JP-05-04 Gemini Adapter

**Priority:** P1

Implement Gemini provider.

## JP-05-05 Local Model Adapter

**Priority:** P2

Add Ollama/open-source provider.

## JP-05-06 Job Analyzer

**Priority:** P0

Extract job requirements and produce structured analysis.

Acceptance: - Required/preferred skills extracted. - Responsibilities
extracted. - Seniority and constraints identified. - Red flags
identified.

## JP-05-07 Explainable Match Score

**Priority:** P0

Compare job analysis with career profile.

Acceptance: - Score is reproducible. - Reasons are displayed. - Skill
gaps are explicit.

## JP-05-08 Job Recommendation

**Priority:** P0

Classify: - Strong Apply - Apply - Review - Low Priority - Do Not Apply

Acceptance: - Recommendation is supported by analysis.

------------------------------------------------------------------------

# EPIC JP-06 --- Job Dashboard

## JP-06-01 Job Inbox

**Priority:** P0

Display normalized jobs.

## JP-06-02 Job Detail

**Priority:** P0

Display job description and AI analysis.

## JP-06-03 Filters

**Priority:** P0

Filter by: - match score - remote - source - status - date - role -
company

## JP-06-04 Shortlist

**Priority:** P0

Allow user to shortlist jobs.

## JP-06-05 Dashboard Summary

**Priority:** P1

Show: - new jobs - high-fit jobs - applications - interviews -
follow-ups

------------------------------------------------------------------------

# EPIC JP-07 --- Application CRM

## JP-07-01 Application Creation

**Priority:** P0

Create application from shortlisted job.

## JP-07-02 Kanban Board

**Priority:** P0

Implement application pipeline.

## JP-07-03 Application Detail

**Priority:** P0

Show complete application record.

## JP-07-04 Follow-up Management

**Priority:** P1

Track follow-up dates and completion.

## JP-07-05 Contacts

**Priority:** P1

Track recruiters/hiring contacts.

------------------------------------------------------------------------

# EPIC JP-08 --- Resume Intelligence

## JP-08-01 Master Resume Data

**Priority:** P0

Generate master resume from career profile.

## JP-08-02 Tailoring Engine

**Priority:** P0

Tailor resume to selected job.

Acceptance: - Relevant experience is prioritized. - Missing skills are
not fabricated. - Output is traceable.

## JP-08-03 Resume Preview

**Priority:** P0

Display generated resume before export.

## JP-08-04 PDF/DOCX Export

**Priority:** P1

Export professional resume.

------------------------------------------------------------------------

# EPIC JP-09 --- Outreach & Interview

## JP-09-01 Cover Letter Generator

**Priority:** P1

Generate tailored cover letter.

## JP-09-02 Outreach Generator

**Priority:** P1

Generate recruiter/networking draft.

Acceptance: - Human approval required before external sending.

## JP-09-03 Interview Preparation

**Priority:** P1

Generate: - likely technical questions - role-specific questions -
candidate talking points - gap preparation

------------------------------------------------------------------------

# EPIC JP-10 --- Automation

## JP-10-01 Scheduler

**Priority:** P1

Implement scheduled background tasks.

## JP-10-02 Daily Job Processing

**Priority:** P1

Automatically ingest configured sources.

## JP-10-03 Daily Brief

**Priority:** P1

Generate daily ranked job summary.

## JP-10-04 Follow-up Reminder

**Priority:** P1

Surface applications requiring follow-up.

------------------------------------------------------------------------

# EPIC JP-11 --- Analytics & Learning

## JP-11-01 Application Metrics

**Priority:** P2

Track: - applications - responses - interviews - offers - conversion
rates

## JP-11-02 Role Performance

**Priority:** P2

Identify which role categories perform best.

## JP-11-03 Source Performance

**Priority:** P2

Identify which job sources produce useful opportunities.

## JP-11-04 Resume Performance

**Priority:** P2

Compare application outcomes by resume variant.

------------------------------------------------------------------------

# EPIC JP-12 --- Security & Operations

## JP-12-01 Secrets Management

**Priority:** P0

Ensure credentials never enter source control.

## JP-12-02 Backup

**Priority:** P0

Automated PocketBase backup procedure.

## JP-12-03 Audit Logging

**Priority:** P1

Track important user/system actions.

## JP-12-04 Error Handling

**Priority:** P0

Implement structured errors and logs.

## JP-12-05 Health Checks

**Priority:** P0

Application and dependency health endpoints.

------------------------------------------------------------------------

# MVP Release Gate

JobPilot MVP is ready when all P0 tasks are complete and the following
end-to-end workflow works:

1.  User signs in.
2.  User creates career profile.
3.  User adds experience and skills.
4.  User imports a job URL or job text.
5.  JobPilot normalizes the job.
6.  AI analyzes the job.
7.  Match score is calculated.
8.  User sees recommendation and reasoning.
9.  User shortlists the job.
10. Application is created.
11. Tailored resume can be generated.
12. Application is tracked.
13. System records the AI operation and important actions.
14. Data survives restart.
15. Backup/restore procedure is documented.

## Post-MVP

-   More source adapters
-   Email ingestion
-   Daily digest
-   Advanced analytics
-   Local model routing
-   Browser-assisted workflows
-   Commercial multi-user architecture
