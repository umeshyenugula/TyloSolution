# TyloSolution — Internship Management, Learning, Evaluation & Certificate Verification Platform

TyloSolution is a full-stack organizational internship ecosystem engineered with **React + Vite + TypeScript + Tailwind CSS**, a **Go modular monolith REST API**, and **Supabase PostgreSQL** (used strictly as a managed PostgreSQL database — **zero Supabase Auth**).

## Key Capabilities

- **Public Organizational Website (`/`)**: Mission, programmes, live internship track catalog (`/internships`), track detail pages (`/internships/:slug`), public QR/CID certificate verification (`/verify`), legal & consent pages (`/privacy-policy`, `/terms`, `/refund-policy`, `/data-protection`), Student Login, and Officer Login (no public Admin Login link).
- **Custom Application-Managed Authentication**: Argon2id password hashing, SHA-256 hashed server-managed `auth_sessions` in `HttpOnly` cookies, CSRF double-submit validation, rate-limited auth endpoints, email verification, password reset with session revocation, invite-only Evaluator activation, and CLI Admin bootstrap (`tylosolution admin create`).
- **Role-Isolated Portals**:
  - **Student (`/student/dashboard`)**: Profile & private file uploads, applications, Razorpay checkout, PDF offer letters, prerequisite-gated learning modules, versioned assignment submissions, performance tracking, certificate PDF downloads, receipts, refund requests, and data access requests.
  - **Evaluator (`/evaluator/dashboard`)**: Track-isolated student access, submission review & grading, optional content editing permission, and track analytics.
  - **Admin (`/admin`)**: Track/module/assignment authoring, application approvals & offer letter issuance, evaluator provisioning & track assignments, marks override with immutable audit trail, Razorpay refund review, achievement threshold configuration, certificate issuance/early-override/revocation, CMS & legal policy versioning, and immutable audit logs.

## Quick Start (Local Development)

### 1. Environment Configuration
Copy `.env.example` to `.env` and set `DATABASE_URL`, `SESSION_SECRET`, `RAZORPAY_*`, `RESEND_API_KEY`, and storage variables.

### 2. Run Database Migrations & Bootstrap First Admin
```powershell
cd backend
go run ./cmd/admin migrate
go run ./cmd/admin admin create --email admin@tylosolution.org --name "Chief Administrator" --password "YourStrong#Password1"
```

### 3. Start Go Backend API
```powershell
cd backend
go run ./cmd/api
```

### 4. Start React Frontend
```powershell
cd frontend
npm install
npm run dev
```

## Automated Verification
```powershell
cd backend; go test -v ./...
cd frontend; npm test; npm run build
```

## Documentation Index
- [Architecture Overview](docs/ARCHITECTURE.md)
- [Database Schema & Integrity](docs/DATABASE.md)
- [REST API Reference](docs/API.md)
- [Security Controls](docs/SECURITY.md)
- [Deployment & Backup Guide](docs/DEPLOYMENT.md)
- [Verification Report](docs/VERIFICATION_REPORT.md)
- [Project Status](PROJECT_STATUS.md)
