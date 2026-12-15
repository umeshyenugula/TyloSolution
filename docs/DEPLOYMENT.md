# Deployment & Operations Guide

## 1. Supabase PostgreSQL Setup (Database Only)
1. Provision a Supabase project and copy the PostgreSQL connection string (`DATABASE_URL` with SSL enabled, e.g. session pooler or direct connection).
2. Do **not** configure or use Supabase Auth.
3. Run migrations and bootstrap the first administrator:
```bash
./tylosolution migrate
./tylosolution admin create --email admin@tylosolution.org --name "Platform Admin" --password "<strong-password>"
```

## 2. Unified Single-Container Hosting on Render (`https://tylosolution.onrender.com`)
Deploy the complete platform (React + Vite frontend + Go REST API + static asset serving + gzip compression + caching) in one unified container using [render.yaml](render.yaml) and the root [Dockerfile](Dockerfile):
- `APP_ENV=production`
- `APP_URL=https://tylosolution.onrender.com`
- `API_URL=https://tylosolution.onrender.com`
- `FRONTEND_ORIGIN=https://tylosolution.onrender.com,https://tylosolution.vercel.app`
- `PUBLIC_VERIFY_BASE_URL=https://tylosolution.onrender.com/verify` (defaults to `${APP_URL}/verify` when omitted)
- `COOKIE_SECURE=true`
- `COOKIE_SAME_SITE=Lax` (first-party `HttpOnly` cookies on the unified origin; zero third-party cookie blocking)
- Secrets: `DATABASE_URL`, `SESSION_SECRET`, `CSRF_SECRET`, `RESEND_API_KEY`, `EMAIL_FROM`, `RAZORPAY_KEY_ID`, `RAZORPAY_KEY_SECRET`, `RAZORPAY_WEBHOOK_SECRET`
- Persistent Disk mounted at `/app/storage_data` (`STORAGE_LOCAL_ROOT=/app/storage_data`) for private student resumes & assignment submissions. Offer Letters & Certificates are dynamically rendered as PDFs from PostgreSQL records.
- Production startup requires live Razorpay credentials (`RAZORPAY_KEY_ID` beginning with `rzp_live_`) and a separate webhook secret. Never put payment secrets in frontend/Vite variables.

## 3. Optional Standalone Frontend Hosting on Vercel (`https://tylosolution.vercel.app`)
If also deploying standalone frontend on Vercel, `frontend/vercel.json` proxies `/api/(.*)` to `https://tylosolution.onrender.com/api/$1` so cookies remain first-party:
- Root Directory: `frontend`
- Build Command: `npm run build`
- Output Directory: `dist`
- `VITE_API_BASE_URL=/api/v1`

## 4. Razorpay Webhook Configuration
Configure Razorpay webhook endpoint and use a webhook secret distinct from the API key secret:
- URL: `https://tylosolution.onrender.com/api/v1/payments/webhooks/razorpay`
- Secret: match `RAZORPAY_WEBHOOK_SECRET` on Render
- Events: `payment.captured`, `payment.failed`, `refund.processed`, `refund.failed`

Checkout orders are priced by the backend and created through Razorpay. Checkout signatures are verified and the payment is confirmed with Razorpay for matching order, amount, currency, and captured status before enrollment is marked paid. Approved refunds are submitted to Razorpay; pending refunds remain in processing until a signed refund webhook confirms the final status. Synthetic payment orders are available only in the automated test environment.

## 5. Browser Sessions, Caching, and Compatibility
- Keep authentication in the server-issued `HttpOnly`, `Secure`, `SameSite` session cookie; do not persist session credentials in browser storage.
- Authenticated API responses are `no-store`. Only public catalog/content responses use short-lived caching; fingerprinted frontend assets use immutable caching.
- Frontend routes are split into on-demand chunks and built for ES2020-compatible browsers. Validate the hosted checkout and cookie behavior on the current Chrome, Firefox, Safari, and Edge versions before release.

## 6. Backup & Recovery
- Enable automated daily Point-in-Time Recovery (PITR) backups in Supabase PostgreSQL.
- Back up the persistent `/app/storage_data` disk on Render (`STORAGE_LOCAL_ROOT`).
- Periodically verify `pg_dump` restoration into a staging PostgreSQL instance and run `./tylosolution migrate`.
