-- TyloSolution PostgreSQL Schema Migration 000001
-- Normalized schema with UUID PKs, strict constraints, and immutable financial/audit history.
-- Note: Supabase PostgreSQL is used purely as a relational database. Supabase Auth is NOT used.

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ============================================================
-- 1. IDENTITY & AUTHENTICATION
-- ============================================================

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('STUDENT', 'EVALUATOR', 'ADMIN')),
    account_status VARCHAR(30) NOT NULL DEFAULT 'PENDING_VERIFICATION'
        CHECK (account_status IN ('PENDING_VERIFICATION', 'ACTIVE', 'SUSPENDED', 'DEACTIVATED')),
    email_verified_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_role_status ON users (role, account_status);

CREATE TABLE IF NOT EXISTS student_profiles (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE RESTRICT,
    full_name VARCHAR(200) NOT NULL,
    phone VARCHAR(30) NOT NULL,
    college VARCHAR(255) NOT NULL,
    degree VARCHAR(150) NOT NULL,
    department VARCHAR(150) NOT NULL,
    academic_year VARCHAR(50) NOT NULL,
    graduation_year INTEGER NOT NULL CHECK (graduation_year BETWEEN 1980 AND 2100),
    country VARCHAR(100) NOT NULL,
    state VARCHAR(100) NOT NULL,
    city VARCHAR(100) NOT NULL,
    profile_image TEXT NULL,
    resume_path TEXT NULL,
    linkedin_url TEXT NULL,
    github_url TEXT NULL,
    portfolio_url TEXT NULL,
    bio TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS evaluator_profiles (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE RESTRICT,
    full_name VARCHAR(200) NOT NULL,
    phone VARCHAR(30) NOT NULL DEFAULT '',
    designation VARCHAR(150) NOT NULL DEFAULT 'Program Evaluator',
    bio TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS admin_profiles (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE RESTRICT,
    full_name VARCHAR(200) NOT NULL,
    designation VARCHAR(150) NOT NULL DEFAULT 'System Administrator',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS auth_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    token_hash VARCHAR(128) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    last_activity_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at TIMESTAMPTZ NULL,
    ip_address VARCHAR(64) NOT NULL DEFAULT '',
    user_agent TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_auth_sessions_user_id ON auth_sessions (user_id);
CREATE INDEX IF NOT EXISTS idx_auth_sessions_expires_at ON auth_sessions (expires_at);

CREATE TABLE IF NOT EXISTS email_verification_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    token_hash VARCHAR(128) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS password_reset_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    token_hash VARCHAR(128) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS account_invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    email VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('EVALUATOR', 'ADMIN')),
    token_hash VARCHAR(128) NOT NULL UNIQUE,
    invited_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    expires_at TIMESTAMPTZ NOT NULL,
    accepted_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 2. INTERNSHIP MANAGEMENT
-- ============================================================

CREATE TABLE IF NOT EXISTS internship_tracks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL UNIQUE,
    domain VARCHAR(120) NOT NULL,
    short_description TEXT NOT NULL,
    description TEXT NOT NULL,
    banner_path TEXT NOT NULL DEFAULT '',
    enrollment_price_paise BIGINT NOT NULL CHECK (enrollment_price_paise >= 0),
    currency VARCHAR(10) NOT NULL DEFAULT 'INR',
    duration_label VARCHAR(100) NOT NULL,
    duration_weeks INTEGER NOT NULL CHECK (duration_weeks > 0),
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NOT NULL,
    application_deadline TIMESTAMPTZ NOT NULL,
    eligibility TEXT NOT NULL,
    prerequisites TEXT NOT NULL DEFAULT '',
    learning_outcomes JSONB NOT NULL DEFAULT '[]'::jsonb,
    available_seats INTEGER NULL CHECK (available_seats IS NULL OR available_seats >= 0),
    payment_policy VARCHAR(40) NOT NULL DEFAULT 'PAYMENT_BEFORE_REVIEW'
        CHECK (payment_policy IN ('PAYMENT_BEFORE_REVIEW', 'PAYMENT_AFTER_ACCEPTANCE', 'EXEMPTION_ALLOWED')),
    refund_policy_summary TEXT NOT NULL DEFAULT '',
    certificate_config JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(30) NOT NULL DEFAULT 'DRAFT'
        CHECK (status IN ('DRAFT', 'PUBLISHED', 'ENROLLMENT_CLOSED', 'IN_PROGRESS', 'COMPLETED', 'ARCHIVED')),
    is_featured BOOLEAN NOT NULL DEFAULT FALSE,
    created_by UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tracks_status_featured ON internship_tracks (status, is_featured);
CREATE INDEX IF NOT EXISTS idx_tracks_domain ON internship_tracks (domain);

CREATE TABLE IF NOT EXISTS track_topics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    track_id UUID NOT NULL REFERENCES internship_tracks(id) ON DELETE RESTRICT,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    display_order INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_track_topics_track ON track_topics (track_id, display_order);

CREATE TABLE IF NOT EXISTS track_evaluators (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    track_id UUID NOT NULL REFERENCES internship_tracks(id) ON DELETE RESTRICT,
    evaluator_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    can_edit_content BOOLEAN NOT NULL DEFAULT FALSE,
    assigned_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at TIMESTAMPTZ NULL,
    UNIQUE (track_id, evaluator_id)
);

CREATE INDEX IF NOT EXISTS idx_track_evaluators_eval ON track_evaluators (evaluator_id) WHERE revoked_at IS NULL;

CREATE TABLE IF NOT EXISTS track_applications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    track_id UUID NOT NULL REFERENCES internship_tracks(id) ON DELETE RESTRICT,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status VARCHAR(30) NOT NULL DEFAULT 'SUBMITTED'
        CHECK (status IN (
            'DRAFT', 'SUBMITTED', 'PAYMENT_PENDING', 'PAYMENT_SUCCESSFUL',
            'UNDER_REVIEW', 'ACCEPTED', 'REJECTED', 'WAITLISTED', 'WITHDRAWN', 'CANCELLED'
        )),
    eligibility_confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    statement_of_purpose TEXT NOT NULL DEFAULT '',
    payment_exempt BOOLEAN NOT NULL DEFAULT FALSE,
    exemption_reason TEXT NOT NULL DEFAULT '',
    admin_notes TEXT NOT NULL DEFAULT '',
    allow_reapply BOOLEAN NOT NULL DEFAULT FALSE,
    reviewed_by UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    reviewed_at TIMESTAMPTZ NULL,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Prevent duplicate active applications for the same student and track unless explicitly allowed
CREATE UNIQUE INDEX IF NOT EXISTS uniq_active_application_student_track
    ON track_applications (track_id, student_id)
    WHERE allow_reapply = FALSE AND status NOT IN ('WITHDRAWN', 'CANCELLED');

CREATE INDEX IF NOT EXISTS idx_applications_student ON track_applications (student_id);
CREATE INDEX IF NOT EXISTS idx_applications_track_status ON track_applications (track_id, status);

CREATE TABLE IF NOT EXISTS application_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES track_applications(id) ON DELETE RESTRICT,
    from_status VARCHAR(30) NOT NULL,
    to_status VARCHAR(30) NOT NULL,
    changed_by UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    reason TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS offer_letters (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES track_applications(id) ON DELETE RESTRICT,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    track_id UUID NOT NULL REFERENCES internship_tracks(id) ON DELETE RESTRICT,
    offer_reference VARCHAR(64) NOT NULL UNIQUE,
    version INTEGER NOT NULL DEFAULT 1,
    storage_key TEXT NOT NULL,
    issued_by UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    issued_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    terms_snapshot TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_offer_letters_app ON offer_letters (application_id);

-- ============================================================
-- 3. LEARNING MANAGEMENT
-- ============================================================

CREATE TABLE IF NOT EXISTS course_modules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    track_id UUID NOT NULL REFERENCES internship_tracks(id) ON DELETE RESTRICT,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    learning_objectives JSONB NOT NULL DEFAULT '[]'::jsonb,
    estimated_minutes INTEGER NOT NULL DEFAULT 60 CHECK (estimated_minutes > 0),
    display_order INTEGER NOT NULL DEFAULT 1,
    is_required BOOLEAN NOT NULL DEFAULT TRUE,
    prerequisite_module_id UUID NULL REFERENCES course_modules(id) ON DELETE RESTRICT,
    version INTEGER NOT NULL DEFAULT 1,
    is_archived BOOLEAN NOT NULL DEFAULT FALSE,
    created_by UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_modules_track_order ON course_modules (track_id, display_order);

CREATE TABLE IF NOT EXISTS module_resources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    module_id UUID NOT NULL REFERENCES course_modules(id) ON DELETE RESTRICT,
    title VARCHAR(255) NOT NULL,
    resource_type VARCHAR(20) NOT NULL CHECK (resource_type IN ('PDF', 'DOCX', 'VIDEO_URL', 'LINK')),
    storage_key TEXT NOT NULL DEFAULT '',
    external_url TEXT NOT NULL DEFAULT '',
    file_size_bytes BIGINT NOT NULL DEFAULT 0,
    mime_type VARCHAR(120) NOT NULL DEFAULT '',
    display_order INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS module_progress (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    module_id UUID NOT NULL REFERENCES course_modules(id) ON DELETE RESTRICT,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status VARCHAR(20) NOT NULL DEFAULT 'NOT_STARTED'
        CHECK (status IN ('LOCKED', 'NOT_STARTED', 'IN_PROGRESS', 'COMPLETED')),
    first_accessed_at TIMESTAMPTZ NULL,
    last_accessed_at TIMESTAMPTZ NULL,
    access_count INTEGER NOT NULL DEFAULT 0,
    completed_at TIMESTAMPTZ NULL,
    completed_module_version INTEGER NULL,
    UNIQUE (module_id, student_id)
);

CREATE TABLE IF NOT EXISTS module_content_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    module_id UUID NOT NULL REFERENCES course_modules(id) ON DELETE RESTRICT,
    version INTEGER NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    changed_by UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    change_summary TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 4. ASSIGNMENTS & EVALUATIONS
-- ============================================================

CREATE TABLE IF NOT EXISTS assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    track_id UUID NOT NULL REFERENCES internship_tracks(id) ON DELETE RESTRICT,
    assignment_number INTEGER NOT NULL CHECK (assignment_number > 0),
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    instructions TEXT NOT NULL,
    max_marks NUMERIC(6,2) NOT NULL CHECK (max_marks > 0),
    passing_marks NUMERIC(6,2) NOT NULL CHECK (passing_marks >= 0 AND passing_marks <= max_marks),
    deadline TIMESTAMPTZ NOT NULL,
    submission_format VARCHAR(50) NOT NULL DEFAULT 'FILE_AND_TEXT',
    allowed_file_types JSONB NOT NULL DEFAULT '["pdf","docx","zip"]'::jsonb,
    max_file_size_bytes BIGINT NOT NULL DEFAULT 10485760 CHECK (max_file_size_bytes > 0),
    reference_material_key TEXT NOT NULL DEFAULT '',
    allow_resubmission BOOLEAN NOT NULL DEFAULT TRUE,
    is_mandatory BOOLEAN NOT NULL DEFAULT TRUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_assignments_track ON assignments (track_id, assignment_number);

CREATE TABLE IF NOT EXISTS assignment_rubrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assignment_id UUID NOT NULL REFERENCES assignments(id) ON DELETE RESTRICT,
    criterion VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    max_marks NUMERIC(6,2) NOT NULL CHECK (max_marks > 0),
    is_mandatory BOOLEAN NOT NULL DEFAULT TRUE,
    display_order INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS assignment_submissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assignment_id UUID NOT NULL REFERENCES assignments(id) ON DELETE RESTRICT,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    version INTEGER NOT NULL DEFAULT 1,
    description TEXT NOT NULL DEFAULT '',
    submission_url TEXT NOT NULL DEFAULT '',
    status VARCHAR(30) NOT NULL DEFAULT 'SUBMITTED'
        CHECK (status IN ('NOT_SUBMITTED', 'SUBMITTED', 'UNDER_EVALUATION', 'EVALUATED', 'RESUBMISSION_REQUIRED', 'RESUBMITTED', 'APPROVED')),
    is_latest BOOLEAN NOT NULL DEFAULT TRUE,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (assignment_id, student_id, version)
);

CREATE INDEX IF NOT EXISTS idx_submissions_assignment_student ON assignment_submissions (assignment_id, student_id, is_latest);

CREATE TABLE IF NOT EXISTS submission_files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    submission_id UUID NOT NULL REFERENCES assignment_submissions(id) ON DELETE RESTRICT,
    original_filename VARCHAR(255) NOT NULL,
    storage_key TEXT NOT NULL,
    mime_type VARCHAR(120) NOT NULL,
    file_size_bytes BIGINT NOT NULL CHECK (file_size_bytes > 0),
    sha256_checksum VARCHAR(64) NOT NULL,
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS assignment_evaluations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    submission_id UUID NOT NULL REFERENCES assignment_submissions(id) ON DELETE RESTRICT,
    assignment_id UUID NOT NULL REFERENCES assignments(id) ON DELETE RESTRICT,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    evaluator_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    marks_awarded NUMERIC(6,2) NOT NULL CHECK (marks_awarded >= 0),
    max_marks_snapshot NUMERIC(6,2) NOT NULL CHECK (max_marks_snapshot > 0 AND marks_awarded <= max_marks_snapshot),
    feedback TEXT NOT NULL,
    rubric_scores JSONB NOT NULL DEFAULT '[]'::jsonb,
    status VARCHAR(30) NOT NULL DEFAULT 'EVALUATED'
        CHECK (status IN ('EVALUATED', 'RESUBMISSION_REQUIRED', 'APPROVED')),
    version INTEGER NOT NULL DEFAULT 1,
    is_official BOOLEAN NOT NULL DEFAULT TRUE,
    is_override BOOLEAN NOT NULL DEFAULT FALSE,
    override_reason TEXT NOT NULL DEFAULT '',
    evaluated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_evaluations_official ON assignment_evaluations (assignment_id, student_id) WHERE is_official = TRUE;

CREATE TABLE IF NOT EXISTS evaluation_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    evaluation_id UUID NOT NULL REFERENCES assignment_evaluations(id) ON DELETE RESTRICT,
    submission_id UUID NOT NULL REFERENCES assignment_submissions(id) ON DELETE RESTRICT,
    assignment_id UUID NOT NULL REFERENCES assignments(id) ON DELETE RESTRICT,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    actor_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    actor_role VARCHAR(20) NOT NULL CHECK (actor_role IN ('EVALUATOR', 'ADMIN')),
    previous_marks NUMERIC(6,2) NULL,
    new_marks NUMERIC(6,2) NOT NULL CHECK (new_marks >= 0),
    feedback TEXT NOT NULL DEFAULT '',
    action_type VARCHAR(30) NOT NULL CHECK (action_type IN ('INITIAL_EVALUATION', 'RE_EVALUATION', 'ADMIN_OVERRIDE')),
    reason TEXT NOT NULL DEFAULT '',
    version INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 5. FINANCIAL MANAGEMENT (RAZORPAY)
-- ============================================================

CREATE TABLE IF NOT EXISTS payment_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES track_applications(id) ON DELETE RESTRICT,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    track_id UUID NOT NULL REFERENCES internship_tracks(id) ON DELETE RESTRICT,
    razorpay_order_id VARCHAR(100) NOT NULL UNIQUE,
    amount_paise BIGINT NOT NULL CHECK (amount_paise >= 0),
    currency VARCHAR(10) NOT NULL DEFAULT 'INR',
    status VARCHAR(30) NOT NULL DEFAULT 'CREATED'
        CHECK (status IN ('CREATED', 'PENDING', 'AUTHORIZED', 'CAPTURED', 'FAILED', 'REFUNDED', 'PARTIALLY_REFUNDED', 'DISPUTED')),
    receipt_number VARCHAR(80) NOT NULL UNIQUE,
    consent_accepted BOOLEAN NOT NULL DEFAULT FALSE,
    consent_version VARCHAR(40) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payment_orders_student ON payment_orders (student_id, application_id);

CREATE TABLE IF NOT EXISTS payment_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES payment_orders(id) ON DELETE RESTRICT,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    track_id UUID NOT NULL REFERENCES internship_tracks(id) ON DELETE RESTRICT,
    razorpay_order_id VARCHAR(100) NOT NULL,
    razorpay_payment_id VARCHAR(100) NOT NULL UNIQUE,
    razorpay_signature VARCHAR(255) NOT NULL DEFAULT '',
    amount_paise BIGINT NOT NULL CHECK (amount_paise >= 0),
    currency VARCHAR(10) NOT NULL DEFAULT 'INR',
    status VARCHAR(30) NOT NULL CHECK (status IN ('AUTHORIZED', 'CAPTURED', 'FAILED', 'REFUNDED', 'PARTIALLY_REFUNDED', 'DISPUTED')),
    gateway_method VARCHAR(50) NOT NULL DEFAULT 'razorpay',
    gateway_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    verified_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS payment_webhook_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id VARCHAR(120) NOT NULL UNIQUE,
    event_type VARCHAR(80) NOT NULL,
    razorpay_order_id VARCHAR(100) NOT NULL DEFAULT '',
    razorpay_payment_id VARCHAR(100) NOT NULL DEFAULT '',
    payload JSONB NOT NULL,
    signature_valid BOOLEAN NOT NULL DEFAULT FALSE,
    processed BOOLEAN NOT NULL DEFAULT FALSE,
    processed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS refund_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID NOT NULL REFERENCES payment_transactions(id) ON DELETE RESTRICT,
    order_id UUID NOT NULL REFERENCES payment_orders(id) ON DELETE RESTRICT,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    requested_amount_paise BIGINT NOT NULL CHECK (requested_amount_paise > 0),
    reason TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING'
        CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'PROCESSED', 'FAILED')),
    reviewed_by UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    review_reason TEXT NOT NULL DEFAULT '',
    reviewed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS refund_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    refund_request_id UUID NOT NULL REFERENCES refund_requests(id) ON DELETE RESTRICT,
    transaction_id UUID NOT NULL REFERENCES payment_transactions(id) ON DELETE RESTRICT,
    razorpay_refund_id VARCHAR(100) NOT NULL UNIQUE,
    amount_paise BIGINT NOT NULL CHECK (amount_paise > 0),
    status VARCHAR(30) NOT NULL,
    gateway_response JSONB NOT NULL DEFAULT '{}'::jsonb,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS payment_receipts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID NOT NULL REFERENCES payment_transactions(id) ON DELETE RESTRICT,
    receipt_number VARCHAR(80) NOT NULL UNIQUE,
    storage_key TEXT NOT NULL,
    issued_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 6. CERTIFICATES & VERIFICATION
-- ============================================================

CREATE TABLE IF NOT EXISTS certificate_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(150) NOT NULL UNIQUE,
    layout_config JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS certificate_configurations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    track_id UUID NULL UNIQUE REFERENCES internship_tracks(id) ON DELETE RESTRICT,
    diamond_min NUMERIC(5,2) NOT NULL DEFAULT 90.00,
    gold_min NUMERIC(5,2) NOT NULL DEFAULT 80.00,
    silver_min NUMERIC(5,2) NOT NULL DEFAULT 65.00,
    bronze_min NUMERIC(5,2) NOT NULL DEFAULT 40.00,
    min_passing_percentage NUMERIC(5,2) NOT NULL DEFAULT 40.00,
    require_all_mandatory_modules BOOLEAN NOT NULL DEFAULT TRUE,
    require_all_mandatory_assignments BOOLEAN NOT NULL DEFAULT TRUE,
    updated_by UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (diamond_min > gold_min AND gold_min > silver_min AND silver_min >= bronze_min AND bronze_min >= 0)
);

CREATE TABLE IF NOT EXISTS certificates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cid VARCHAR(40) NOT NULL UNIQUE,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    track_id UUID NOT NULL REFERENCES internship_tracks(id) ON DELETE RESTRICT,
    application_id UUID NOT NULL REFERENCES track_applications(id) ON DELETE RESTRICT,
    student_name_snapshot VARCHAR(200) NOT NULL,
    track_title_snapshot VARCHAR(255) NOT NULL,
    duration_snapshot VARCHAR(100) NOT NULL,
    final_percentage NUMERIC(5,2) NOT NULL CHECK (final_percentage >= 0 AND final_percentage <= 100),
    achievement_level VARCHAR(20) NOT NULL CHECK (achievement_level IN ('DIAMOND', 'GOLD', 'SILVER', 'BRONZE')),
    status VARCHAR(20) NOT NULL DEFAULT 'VALID' CHECK (status IN ('VALID', 'REVOKED', 'SUPERSEDED')),
    is_early_override BOOLEAN NOT NULL DEFAULT FALSE,
    early_override_reason TEXT NOT NULL DEFAULT '',
    outstanding_conditions JSONB NOT NULL DEFAULT '[]'::jsonb,
    issued_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    issued_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    storage_key TEXT NOT NULL,
    verification_url TEXT NOT NULL,
    version INTEGER NOT NULL DEFAULT 1,
    superseded_by_id UUID NULL REFERENCES certificates(id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_certificates_student_track ON certificates (student_id, track_id);

CREATE TABLE IF NOT EXISTS certificate_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    certificate_id UUID NOT NULL REFERENCES certificates(id) ON DELETE RESTRICT,
    cid VARCHAR(40) NOT NULL,
    version INTEGER NOT NULL,
    storage_key TEXT NOT NULL,
    final_percentage NUMERIC(5,2) NOT NULL,
    achievement_level VARCHAR(20) NOT NULL,
    issued_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    reason TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS certificate_revocation_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    certificate_id UUID NOT NULL REFERENCES certificates(id) ON DELETE RESTRICT,
    cid VARCHAR(40) NOT NULL,
    revoked_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    reason TEXT NOT NULL,
    revoked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS certificate_verification_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cid VARCHAR(40) NOT NULL,
    certificate_id UUID NULL REFERENCES certificates(id) ON DELETE RESTRICT,
    result_status VARCHAR(20) NOT NULL CHECK (result_status IN ('VALID', 'REVOKED', 'NOT_FOUND', 'SUPERSEDED')),
    ip_address VARCHAR(64) NOT NULL DEFAULT '',
    user_agent TEXT NOT NULL DEFAULT '',
    verified_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 7. LEGAL, COMPLIANCE & CONSENT
-- ============================================================

CREATE TABLE IF NOT EXISTS legal_policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    policy_type VARCHAR(30) NOT NULL UNIQUE
        CHECK (policy_type IN ('PRIVACY_POLICY', 'TERMS', 'REFUND_POLICY', 'DATA_PROTECTION')),
    title VARCHAR(200) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS policy_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    policy_id UUID NOT NULL REFERENCES legal_policies(id) ON DELETE RESTRICT,
    policy_type VARCHAR(30) NOT NULL,
    version VARCHAR(40) NOT NULL,
    content_markdown TEXT NOT NULL,
    effective_from TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (policy_type, version)
);

CREATE TABLE IF NOT EXISTS user_consents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    policy_type VARCHAR(30) NOT NULL,
    policy_version VARCHAR(40) NOT NULL,
    purpose VARCHAR(80) NOT NULL,
    ip_address VARCHAR(64) NOT NULL DEFAULT '',
    user_agent TEXT NOT NULL DEFAULT '',
    accepted_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_consents_user ON user_consents (user_id, policy_type);

CREATE TABLE IF NOT EXISTS data_access_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    request_type VARCHAR(20) NOT NULL CHECK (request_type IN ('ACCESS', 'CORRECTION', 'DELETION')),
    details TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN', 'IN_REVIEW', 'COMPLETED', 'DENIED')),
    admin_notes TEXT NOT NULL DEFAULT '',
    handled_by UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    handled_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 8. ADMINISTRATION, CMS, NOTIFICATIONS & AUDIT
-- ============================================================

CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_id UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    actor_role VARCHAR(30) NOT NULL DEFAULT 'SYSTEM',
    action VARCHAR(100) NOT NULL,
    entity_type VARCHAR(60) NOT NULL,
    entity_id VARCHAR(100) NOT NULL DEFAULT '',
    old_values JSONB NULL,
    new_values JSONB NULL,
    reason TEXT NOT NULL DEFAULT '',
    ip_address VARCHAR(64) NOT NULL DEFAULT '',
    request_id VARCHAR(80) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_entity ON audit_logs (entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created ON audit_logs (created_at DESC);

-- Prevent modification or deletion of immutable audit logs
CREATE OR REPLACE FUNCTION prevent_audit_log_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'audit_logs are immutable and cannot be updated or deleted';
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_audit_logs_immutable_update ON audit_logs;
CREATE TRIGGER trg_audit_logs_immutable_update
    BEFORE UPDATE OR DELETE ON audit_logs
    FOR EACH ROW EXECUTE FUNCTION prevent_audit_log_mutation();

CREATE TABLE IF NOT EXISTS notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    title VARCHAR(200) NOT NULL,
    message TEXT NOT NULL,
    category VARCHAR(40) NOT NULL DEFAULT 'GENERAL',
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    link_url TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notifications_user_unread ON notifications (user_id, is_read, created_at DESC);

CREATE TABLE IF NOT EXISTS notification_preferences (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE RESTRICT,
    email_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    in_app_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS system_settings (
    key VARCHAR(120) PRIMARY KEY,
    value JSONB NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    updated_by UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cms_contents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    section_key VARCHAR(100) NOT NULL UNIQUE,
    title VARCHAR(200) NOT NULL,
    content JSONB NOT NULL,
    is_published BOOLEAN NOT NULL DEFAULT TRUE,
    updated_by UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS contact_enquiries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name VARCHAR(200) NOT NULL,
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(30) NOT NULL DEFAULT '',
    subject VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'NEW' CHECK (status IN ('NEW', 'IN_PROGRESS', 'RESOLVED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS file_metadata (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    storage_key TEXT NOT NULL UNIQUE,
    owner_id UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    category VARCHAR(50) NOT NULL,
    original_filename VARCHAR(255) NOT NULL,
    mime_type VARCHAR(120) NOT NULL,
    file_size_bytes BIGINT NOT NULL CHECK (file_size_bytes >= 0),
    sha256 VARCHAR(64) NOT NULL DEFAULT '',
    is_private BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
