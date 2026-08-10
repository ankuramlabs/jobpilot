# JobPilot --- Product Requirements Document

## 1. Product Vision

JobPilot acts as a personal career intelligence layer between job
sources and the user's application workflow.

## 2. Core Workflow

Discover → Normalize → Analyze → Match → Shortlist → Tailor → Apply →
Track → Learn.

## 3. MVP Modules

### Dashboard

Show: - New jobs - High-fit jobs - Applications - Follow-ups -
Interviews - Recent AI insights

### Job Inbox

Each job should contain: - Title - Company - Location - Remote status -
Compensation - Source - Source URL - Posted date - Description -
Status - Match score - Priority

### Job Intelligence

AI should extract: - Responsibilities - Required skills - Preferred
skills - Experience requirements - Seniority - Location restrictions -
Compensation - Remote/time-zone constraints - Skill gaps - Red flags -
Candidate fit - Recommendation

### Career Profile

Maintain the authoritative professional profile: - Personal/professional
summary - Work history - Skills - Projects - Certifications -
Education - Achievements - Career preferences - Evidence for skills

### Resume Studio

-   Maintain master resume data.
-   Tailor resume to a selected job.
-   Never invent experience.
-   Export PDF/DOCX.
-   Preserve traceability from generated claims to source evidence.

### Application Tracker

Statuses: Interesting → Shortlisted → Preparing → Applied → Recruiter
Contact → Interview → Offer → Closed.

### AI Assistant

Answer questions about: - Jobs - Applications - Skill gaps - Resume
choices - Follow-ups - Interview preparation - Career trends within the
user's own data.

## 4. AI Requirements

The AI layer must support multiple providers through a common
abstraction: - OpenAI - Z.AI - Gemini - Local/open-source models

Provider selection should be configurable per operation.

## 5. Human Approval

The system may prepare application materials and outreach, but
consequential external actions require explicit user approval.

## 6. Data Quality

Duplicate jobs should be detected. Expired jobs should be marked. Every
AI-generated career claim should be traceable to stored career evidence
where possible.

## 7. Non-Functional Requirements

-   Responsive UI.
-   Low JavaScript footprint.
-   Secure authentication.
-   Persistent backups.
-   Structured logging.
-   Provider failure handling.
-   Exportable user data.
