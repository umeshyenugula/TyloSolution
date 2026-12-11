# Security Architecture

- **Custom Authentication (No Supabase Auth)**: Passwords are hashed using Argon2id (`m=65536, t=3, p=2`) with 16-byte cryptographic random salts.
- **Server-Managed Sessions**: 32-byte random opaque session tokens are transmitted strictly in `HttpOnly`, `SameSite` cookies (`Secure=true` enforced in staging/production). Only SHA-256 hashes are persisted in `auth_sessions`.
- **CSRF & Rate Limiting**: Cookie-authenticated mutations require matching `X-CSRF-Token` header against the `tylo_csrf` cookie. Auth endpoints enforce sliding-window IP rate limiting.
- **Role & Track Isolation**: Backend middleware enforces `STUDENT`, `EVALUATOR`, and `ADMIN` boundaries. Evaluators are additionally scoped per `track_evaluators` assignment and `can_edit_content` capability.
- **Input & File Security**: Strict JSON decoding (`DisallowUnknownFields`), upload size limits, extension + magic-byte validation (`%PDF-`, `PK\x03\x04`, PNG/JPEG), path-traversal prevention, and private storage keys.
- **Financial Security**: Order amounts are computed exclusively server-side from track pricing; Razorpay checkout signatures and webhooks are verified using HMAC-SHA256 with idempotent event recording.
- **Privacy & Auditability**: Public certificate verification omits all student PII, marks, and payment info. `audit_logs` carries a database trigger rejecting `UPDATE` and `DELETE` operations.
