# Architecture Documentation

## System Overview
TyloSolution uses a **modular monolith** in Go (`backend/`) paired with a **React + TypeScript SPA** (`frontend/`), backed by **Supabase PostgreSQL**.

### Backend Modules (`backend/internal/`)
- `config`: Typed environment validation with fail-fast production guards.
- `database`: `pgx/v5` pool, embedded SQL migration runner (`schema_migrations`), `Store` interface, `PgStore` PostgreSQL implementation, and `MemStore` deterministic test store.
- `middleware`: Request ID correlation, structured JSON logging with secret redaction, CORS allowlisting, security headers, sliding-window rate limiter, CSRF double-submit protection, session verification, and RBAC `RequireRole`.
- `auth`: Argon2id hashing, opaque random tokens stored as SHA-256 hashes, student registration with consent capture, evaluator invite workflow, CLI admin creation, and password reset with full session revocation.
- `applications`: Duplicate-safe track applications, admin accept/reject workflow, and PDF offer letter generation (`fpdf`).
- `payments`: Backend-priced Razorpay order creation, HMAC-SHA256 payment signature verification, idempotent webhook processing, PDF receipts, and refund workflow.
- `learning`: Sequential module prerequisite enforcement, server-side access counting, and idempotent module completion.
- `assignments` & `evaluations`: Versioned submissions, magic-byte file verification, evaluator track-level isolation, rubric enforcement, immutable evaluation history, and admin marks override.
- `scoring`: Centralized official marks aggregation and configurable achievement tier classification (`Diamond`, `Gold`, `Silver`, `Bronze`, `Not Qualified`).
- `certificates` & `verification`: Cryptographic `TYLO-YYYY-XXXXXXXX` CID generator, landscape maroon/gold PDF renderer with QR code, early-override tracking, revocation, reissuance, and privacy-preserving public verification.
- `audit` & `legal`: Immutable audit log trail (DB trigger blocks `UPDATE`/`DELETE`), policy versioning, user consents, and data access requests.

### Frontend Isolation (`frontend/src/layouts/`)
- `PublicLayout`: Public site, listings, `/verify`, Student & Officer login links (no Admin link).
- `StudentLayout`, `EvaluatorLayout`, `AdminLayout`: Physically separated route trees, sidebars, and role guards backed by server-side RBAC enforcement.
