# Database Schema Documentation

Migrations live in `backend/migrations/`:
- `000001_init_schema.sql`: Core normalized schema with UUID primary keys, `ON DELETE RESTRICT` on critical financial, academic, evaluation, and certificate history, check constraints, and immutable `audit_logs` trigger (`prevent_audit_log_mutation`).
- `000002_seed_defaults.sql`: Seeds default legal policy versions (`PRIVACY_POLICY`, `TERMS`, `REFUND_POLICY`, `DATA_PROTECTION`), default achievement thresholds (`90/80/65/40`), initial CMS content, and 3 published internship tracks. **Zero hardcoded user/admin/evaluator credentials are seeded.**

## Table Groups
1. **Identity & Auth**: `users`, `student_profiles`, `evaluator_profiles`, `admin_profiles`, `auth_sessions`, `email_verification_tokens`, `password_reset_tokens`, `account_invitations`.
2. **Internships & Applications**: `internship_tracks`, `track_topics`, `track_evaluators`, `track_applications` (with partial unique index `uniq_active_application_student_track`), `application_status_history`, `offer_letters`.
3. **Learning**: `course_modules`, `module_resources`, `module_progress`, `module_content_versions`.
4. **Assignments & Evaluations**: `assignments`, `assignment_rubrics`, `assignment_submissions`, `submission_files`, `assignment_evaluations`, `evaluation_history`.
5. **Financials**: `payment_orders`, `payment_transactions`, `payment_webhook_events`, `refund_requests`, `refund_transactions`, `payment_receipts`.
6. **Certificates**: `certificate_templates`, `certificate_configurations`, `certificates` (`cid UNIQUE`), `certificate_versions`, `certificate_revocation_history`, `certificate_verification_logs`.
7. **Compliance & Operations**: `legal_policies`, `policy_versions`, `user_consents`, `data_access_requests`, `audit_logs`, `notifications`, `notification_preferences`, `system_settings`, `cms_contents`, `contact_enquiries`, `file_metadata`.
