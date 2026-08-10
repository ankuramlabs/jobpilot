# JobPilot --- Architecture & PocketBase Schema Review v1.1

## Decision

Proceed with a modular-monolith MVP using Go + HTMX + TailwindCSS +
Lucide Icons + Vanilla JS/Alpine.js + PocketBase.

## Architectural boundaries

### Go application

Owns: - HTTP routes and server-rendered views - Job source adapters -
Job normalization/deduplication - AI provider abstraction - Job analysis
orchestration - Matching/scoring - Resume/cover-letter/outreach
generation - Application workflow logic - Scheduled jobs -
Notifications - Audit/event handling

### PocketBase

Owns: - Authentication - Persistent collections - File storage - Basic
CRUD/API - Admin interface for development/operations

The business logic should remain in Go rather than becoming tightly
coupled to PocketBase hooks.

## Recommended collections

### users

Use PocketBase's auth collection.

### career_profiles

One primary profile per user for MVP.

Fields: - user - headline - summary - location - timezone -
remote_preference - target_roles - target_locations - minimum_salary -
salary_currency - preferred_employment_types - availability - created -
updated

### experiences

Fields: - career_profile - company - title - employment_type -
start_date - end_date - current - summary - achievements -
technologies - evidence - sort_order

### skills

Fields: - career_profile - name - category - proficiency -
years_experience - last_used - evidence - confidence

### projects

Fields: - career_profile - name - summary - technologies - outcomes -
url - evidence - sort_order

### job_sources

Fields: - name - type - base_url - feed_url - enabled -
polling_interval - configuration - last_success - last_error

### jobs

Fields: - source - external_id - source_url - company - title -
description - location - remote_type - employment_type - salary_min -
salary_max - salary_currency - posted_at - discovered_at -
content_hash - status - expires_at

Recommended status: new, analyzed, shortlisted, archived, expired

Unique/deduplication strategy: - Prefer source + external_id. - Fall
back to normalized company + title + location + content_hash.

### job_analyses

Fields: - job - model_provider - model - summary - responsibilities -
required_skills - preferred_skills - seniority - constraints -
compensation_analysis - skill_gaps - red_flags - fit_score -
confidence - recommendation - analyzed_at

### applications

Fields: - user - job - status - priority - applied_at -
resume_document - cover_letter_document - outreach_document -
primary_contact - follow_up_date - notes - outcome - closed_at

### documents

Fields: - user - type - name - job - version - file - generated_by -
prompt_version - created

Types: master_resume, tailored_resume, cover_letter, outreach,
interview_notes

### ai_runs

Fields: - user - operation - provider - model - source_type -
source_id - input_hash - output_reference - status - latency_ms -
token_input - token_output - estimated_cost - error - created

### contacts

Fields: - user - name - company - role - source - profile_url - email -
notes

### follow_ups

Fields: - user - application - due_date - type - status - notes -
completed_at

### audit_events

Fields: - user - action - object_type - object_id - metadata - created

## Relationships

career_profile → experiences → skills → projects

job_source → jobs

job → job_analysis → applications

application → documents → contacts → follow_ups

AI operations → ai_runs

## Important design decisions

### Do not store large AI prompts/results directly in every business record

Keep normalized business data in its collection and retain AI execution
metadata in `ai_runs`.

### Do not make job analysis immutable

Allow re-analysis when: - prompt version changes - model changes -
source content changes - user requests re-analysis

### Preserve provenance

Generated career material must be traceable to: - career profile -
experience - skill - project - source job

### Soft deletion

Prefer status/archival fields for jobs and applications rather than
destructive deletion.

## Security

PocketBase rules must enforce user ownership for: - career data -
applications - documents - contacts - follow-ups - AI run history

Job-source records may be global/system-owned.

## MVP simplifications

Do NOT initially build: - semantic/vector search - complex knowledge
graph - multi-agent architecture - browser automation - LinkedIn
scraping - automated LinkedIn messaging - autonomous applications -
multi-tenant billing

These can be evaluated after the personal workflow is proven.
