# JobPilot --- Data Model

## Core Collections

### users

-   id
-   email
-   display_name
-   created_at

### career_profiles

-   user_id
-   headline
-   summary
-   location
-   remote_preferences
-   salary_preferences
-   target_roles
-   target_industries
-   timezone_preferences

### experiences

-   career_profile_id
-   company
-   title
-   start_date
-   end_date
-   description
-   achievements
-   technologies
-   evidence_notes

### skills

-   career_profile_id
-   name
-   category
-   proficiency
-   years_experience
-   last_used
-   evidence
-   confidence

### projects

-   career_profile_id
-   name
-   description
-   technologies
-   outcomes
-   url
-   evidence

### jobs

-   source
-   source_url
-   external_id
-   company
-   title
-   description
-   location
-   remote_type
-   salary_min
-   salary_max
-   salary_currency
-   posted_at
-   discovered_at
-   status
-   content_hash

### job_analysis

-   job_id
-   responsibilities
-   required_skills
-   preferred_skills
-   seniority
-   constraints
-   salary_analysis
-   skill_gaps
-   red_flags
-   fit_score
-   recommendation
-   model
-   analyzed_at

### applications

-   user_id
-   job_id
-   status
-   applied_at
-   resume_version
-   cover_letter
-   outreach
-   contact
-   notes
-   follow_up_date
-   outcome

### documents

-   user_id
-   type
-   name
-   storage_path
-   source_job_id
-   version
-   generated_by
-   created_at

### ai_runs

-   operation
-   provider
-   model
-   input_reference
-   output_reference
-   tokens/cost if available
-   status
-   created_at

### audit_events

-   user_id
-   action
-   object_type
-   object_id
-   metadata
-   timestamp

## Relationships

career_profile → experiences, skills, projects job → job_analysis job →
applications application → generated documents AI runs → source object +
generated result

## Data Integrity

Use content hashes and external IDs for deduplication. Preserve source
URLs and timestamps.
