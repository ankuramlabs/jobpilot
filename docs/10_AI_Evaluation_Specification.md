# JobPilot --- Prompt & AI Evaluation Specification

## Prompt versioning

Every production prompt must have a version identifier.

Example: job_analysis_v1 job_match_v1 resume_tailor_v1

## Evaluation principle

AI output should be evaluated against structured expected fields, not
merely judged by prose quality.

## Job Analysis Evaluation

Check: - required skills recall - preferred skill precision - seniority
accuracy - remote/location accuracy - salary extraction - red flag
detection - hallucination rate

## Matching Evaluation

A good match explanation must: - cite candidate evidence - distinguish
hard requirements from preferences - identify gaps - explain the
recommendation

## Resume Evaluation

Check: - factual accuracy - ATS readability - job relevance - no
fabricated claims - appropriate seniority - consistent dates/titles

## Outreach Evaluation

Check: - recipient relevance - job relevance - specificity - brevity -
no false claims - no spam-like repetition

## Human Review

During MVP, manually review a representative sample of AI outputs and
record: - accepted - edited - rejected - reason

Use this feedback to improve prompts and scoring.
