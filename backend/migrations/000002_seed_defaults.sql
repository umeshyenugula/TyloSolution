-- TyloSolution Seed Defaults Migration 000002
-- Seeds default legal policies, default certificate configuration, CMS organizational content, and initial internship tracks.
-- Note: Does NOT seed any default admin or evaluator credentials (zero hardcoded passwords).

INSERT INTO legal_policies (id, policy_type, title) VALUES
    ('11111111-1111-1111-1111-111111111101', 'PRIVACY_POLICY', 'Privacy Policy'),
    ('11111111-1111-1111-1111-111111111102', 'TERMS', 'Terms and Conditions'),
    ('11111111-1111-1111-1111-111111111103', 'REFUND_POLICY', 'Refund & Cancellation Policy'),
    ('11111111-1111-1111-1111-111111111104', 'DATA_PROTECTION', 'Data Protection & Governance Notice')
ON CONFLICT (policy_type) DO NOTHING;

INSERT INTO policy_versions (policy_id, policy_type, version, content_markdown, is_active) VALUES
    ('11111111-1111-1111-1111-111111111101', 'PRIVACY_POLICY', 'v1.0',
     'TyloSolution collects only the personal, academic, and assessment information strictly necessary to administer internships, verify eligibility, evaluate assignments, process enrollment payments via Razorpay, and issue verifiable achievement certificates. Sensitive documents (resumes, submissions, certificates) are stored privately with role-restricted access. Public certificate verification exposes only authenticity status, recipient name, track title, achievement tier, and issue date.',
     TRUE),
    ('11111111-1111-1111-1111-111111111102', 'TERMS', 'v1.0',
     'By registering for or enrolling in a TyloSolution internship programme, you agree to submit authentic academic work, abide by evaluation integrity rules, and acknowledge that enrollment payment does not bypass administrative eligibility review or academic completion thresholds required for certification.',
     TRUE),
    ('11111111-1111-1111-1111-111111111103', 'REFUND_POLICY', 'v1.0',
     'Full refunds are eligible when a track is cancelled by TyloSolution, duplicate gateway charges occur, or an application is rejected prior to programme commencement. Partial or administrative refunds may be requested through the Student Dashboard and are processed exclusively via Razorpay after administrative verification. Enrolled students who have accessed learning modules and received offer letters are subject to programme-specific refund eligibility windows.',
     TRUE),
    ('11111111-1111-1111-1111-111111111104', 'DATA_PROTECTION', 'v1.0',
     'TyloSolution enforces data minimization, Argon2id credential protection, server-managed HttpOnly sessions, and immutable audit logging. Students may submit formal data access, correction, or deletion/anonymization requests from their Settings portal, subject to statutory financial and academic record retention obligations.',
     TRUE)
ON CONFLICT (policy_type, version) DO NOTHING;

INSERT INTO certificate_templates (name, layout_config, is_active) VALUES
    ('TyloSolution Classic Maroon & Gold', '{"background":"#FFFFFF","accent":"#762B42","gold":"#C6A46A","orientation":"landscape"}'::jsonb, TRUE)
ON CONFLICT (name) DO NOTHING;

-- Global default certificate threshold configuration (track_id IS NULL)
INSERT INTO certificate_configurations (id, track_id, diamond_min, gold_min, silver_min, bronze_min, min_passing_percentage, require_all_mandatory_modules, require_all_mandatory_assignments)
SELECT '22222222-2222-2222-2222-222222222201', NULL, 90.00, 80.00, 65.00, 40.00, 40.00, TRUE, TRUE
WHERE NOT EXISTS (SELECT 1 FROM certificate_configurations WHERE track_id IS NULL);

INSERT INTO system_settings (key, value, description) VALUES
    ('email_verification_required', 'true'::jsonb, 'Require email verification before activating newly registered student accounts'),
    ('organization_contact', '{"email":"admissions@tylosolution.org","phone":"+91 80 4120 8890","address":"TyloSolution Academic & Technology Campus, Bengaluru, Karnataka, India","hours":"Mon - Sat, 09:30 AM - 06:30 PM IST"}'::jsonb, 'Public organization contact information')
ON CONFLICT (key) DO NOTHING;

INSERT INTO cms_contents (section_key, title, content, is_published) VALUES
    ('announcement_banner', 'Platform Announcement', '{"enabled":true,"badge":"Admissions Open 2026","text":"Applications are now open for Cohort 2026 Industry-Aligned Internship Tracks with verified achievement certification."}'::jsonb, TRUE),
    ('faqs', 'Frequently Asked Questions', '{"items":[{"question":"How does TyloSolution evaluate and certify interns?","answer":"Every enrolled student completes structured modules and graded assignments reviewed by assigned track evaluators. Final scores aggregate official marks into Diamond (90-100%), Gold (80-89.99%), Silver (65-79.99%), and Bronze (40-64.99%) achievement tiers."},{"question":"Does payment guarantee automatic admission?","answer":"No. Payment and administrative admission are independent events. Every application is reviewed against track eligibility criteria, and rejected pre-commencement applications qualify for refund under our Refund Policy."},{"question":"How can employers verify a TyloSolution certificate?","answer":"Employers can scan the QR code printed on the certificate or enter the unique Certificate ID (e.g., TYLO-2026-XXXXXXXX) on the public /verify portal to confirm authenticity without logging in."}]}'::jsonb, TRUE)
ON CONFLICT (section_key) DO NOTHING;

-- Initial published internship tracks (modifiable by Admin)
INSERT INTO internship_tracks (
    id, title, slug, domain, short_description, description, enrollment_price_paise, currency,
    duration_label, duration_weeks, start_date, end_date, application_deadline, eligibility,
    prerequisites, learning_outcomes, available_seats, payment_policy, refund_policy_summary, status, is_featured
) VALUES
    (
        '33333333-3333-3333-3333-333333333301',
        'Full Stack Web Engineering',
        'full-stack-web-engineering',
        'Software Engineering',
        'Master production web architecture with TypeScript, React, Go REST APIs, and PostgreSQL database systems.',
        'An intensive industry-structured internship guiding students from foundational web semantics through production RESTful services, relational database modeling, automated testing, and cloud deployment.',
        249900, 'INR', '8 Weeks', 8,
        NOW() + INTERVAL '14 days', NOW() + INTERVAL '70 days', NOW() + INTERVAL '10 days',
        'Undergraduate or postgraduate students in Computer Science, IT, or equivalent engineering disciplines.',
        'Basic familiarity with programming fundamentals and Git version control.',
        '["Architect modular React & TypeScript interfaces","Design normalized PostgreSQL schemas and migrations","Build authenticated Go REST APIs","Implement automated verification and deployment pipelines"]'::jsonb,
        120, 'PAYMENT_BEFORE_REVIEW',
        '100% refund if application is rejected prior to cohort start or track is cancelled.',
        'PUBLISHED', TRUE
    ),
    (
        '33333333-3333-3333-3333-333333333302',
        'Cloud & DevSecOps Systems',
        'cloud-devsecops-systems',
        'Cloud & Infrastructure',
        'Build resilient containerized infrastructure, CI/CD security gates, observability stacks, and hardened Linux workloads.',
        'Gain practical engineering competence in container orchestration, infrastructure security hardening, automated scanning, structured observability, and incident resilience.',
        299900, 'INR', '10 Weeks', 10,
        NOW() + INTERVAL '21 days', NOW() + INTERVAL '91 days', NOW() + INTERVAL '15 days',
        'Students and recent graduates interested in systems engineering, cloud operations, or application security.',
        'Basic command-line literacy and understanding of HTTP/networking.',
        '["Containerize multi-tier applications securely","Implement least-privilege IAM and secrets hygiene","Design reproducible CI/CD verification gates","Monitor system health with structured telemetry"]'::jsonb,
        80, 'PAYMENT_BEFORE_REVIEW',
        '100% refund prior to acceptance or within 7 days if no learning modules have been accessed.',
        'PUBLISHED', TRUE
    ),
    (
        '33333333-3333-3333-3333-333333333303',
        'Applied Data Analytics & Engineering',
        'applied-data-analytics-engineering',
        'Data & Analytics',
        'Design analytical SQL pipelines, statistical evaluation models, and executive decision dashboards from raw operational data.',
        'Learn structured data modeling, ETL verification, KPI governance, and reproducible reporting workflows used by enterprise analytics teams.',
        229900, 'INR', '6 Weeks', 6,
        NOW() + INTERVAL '10 days', NOW() + INTERVAL '52 days', NOW() + INTERVAL '7 days',
        'Students from Engineering, Mathematics, Statistics, Economics, or Business Analytics programmes.',
        'Comfort with spreadsheets or basic SQL queries.',
        '["Write analytical SQL with window functions and CTEs","Validate data integrity and schema contracts","Build reproducible metrics pipelines","Present evidence-backed technical insights"]'::jsonb,
        100, 'PAYMENT_BEFORE_REVIEW',
        'Full refund upon pre-commencement rejection or duplicate payment.',
        'PUBLISHED', TRUE
    )
ON CONFLICT (slug) DO NOTHING;

-- Seed modules & assignments for Full Stack Web Engineering
INSERT INTO course_modules (id, track_id, title, description, learning_objectives, estimated_minutes, display_order, is_required) VALUES
    ('44444444-4444-4444-4444-444444444401', '33333333-3333-3333-3333-333333333301', 'Module 1: Web Architecture & HTTP Foundations', 'Understand client-server protocols, semantic markup, accessibility, and browser security headers.', '["Explain HTTP request/response lifecycles","Structure semantic accessible HTML","Configure CSP and CORS principles"]'::jsonb, 90, 1, TRUE),
    ('44444444-4444-4444-4444-444444444402', '33333333-3333-3333-3333-333333333301', 'Module 2: TypeScript & Component Engineering', 'Build strongly typed React applications with clean layout isolation and predictable state transitions.', '["Model domain types in TypeScript","Build accessible reusable UI components","Manage async loading and error states"]'::jsonb, 120, 2, TRUE),
    ('44444444-4444-4444-4444-444444444403', '33333333-3333-3333-3333-333333333301', 'Module 3: Go Services, Auth & PostgreSQL', 'Implement secure session authentication, RBAC middleware, and transactional PostgreSQL queries.', '["Hash passwords with Argon2id","Enforce RBAC in middleware","Execute parameterized transactions"]'::jsonb, 150, 3, TRUE)
ON CONFLICT DO NOTHING;

INSERT INTO assignments (id, track_id, assignment_number, title, description, instructions, max_marks, passing_marks, deadline, submission_format, is_mandatory, is_active) VALUES
    ('55555555-5555-5555-5555-555555555501', '33333333-3333-3333-3333-333333333301', 1, 'REST API Contract & Schema Design', 'Design a normalized PostgreSQL schema and OpenAPI specification for an academic portal.', 'Submit a PDF architecture brief along with SQL migration scripts and a repository URL.', 100.00, 40.00, NOW() + INTERVAL '35 days', 'FILE_AND_TEXT', TRUE, TRUE),
    ('55555555-5555-5555-5555-555555555502', '33333333-3333-3333-3333-333333333301', 2, 'Full-Stack Authenticated Capstone', 'Deliver an end-to-end authenticated application with role isolation and automated verification tests.', 'Upload your technical walkthrough PDF/ZIP and include test execution evidence.', 100.00, 40.00, NOW() + INTERVAL '60 days', 'FILE_AND_TEXT', TRUE, TRUE)
ON CONFLICT DO NOTHING;
