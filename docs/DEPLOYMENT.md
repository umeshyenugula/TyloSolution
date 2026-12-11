# Deployment & Operations Guide

## 1. Supabase PostgreSQL Setup (Database Only)
1. Provision a Supabase project and copy the PostgreSQL connection string (`DATABASE_URL` with SSL enabled, e.g. session pooler or direct connection).
2. Do **not** configure or use Supabase Auth.
3. Run migrations and bootstrap the first administrator:
```bash
./tylosolution migrate
./tylosolution admin create --email admin@tylosolution.org --name "Platform Admin" --password "<strong-password>"
```

## 2. Backend Hosting (Render — `https://tylosolution.onrender.com`)
Use [render.yaml](render.yaml) (or `backend/Dockerfile` with `dockerContext: ./backend` and health check `/healthz`) and set:
- `APP_ENV=production`
- `APP_URL=https://tylosolution.vercel.app`
- `API_URL=https://tylosolution.onrender.com`
- `FRONTEND_ORIGIN=https://tylosolution.vercel.app`
- `PUBLIC_VERIFY_BASE_URL=https://tylosolution.vercel.app/verify`
- `COOKIE_SECURE=true`
- `COOKIE_SAME_SITE=None` (required for cross-origin cookies between `tylosolution.vercel.app` and `tylosolution.onrender.com`)
- Secrets: `DATABASE_URL`, `SESSION_SECRET`, `CSRF_SECRET`, `RESEND_API_KEY`, `EMAIL_FROM`, `RAZORPAY_KEY_ID`, `RAZORPAY_KEY_SECRET`, `RAZORPAY_WEBHOOK_SECRET`
- Persistent Disk mounted at `/app/storage_data` (`STORAGE_LOCAL_ROOT=/app/storage_data`) for private student resumes & assignment submissions. Offer Letters & Certificates are dynamically rendered as PDFs from PostgreSQL records.

## 3. Frontend Hosting (Vercel — `https://tylosolution.vercel.app`)
- Root Directory: `frontend`
- Build Command: `npm run build`
- Output Directory: `dist`
- Routing & Proxy: `frontend/vercel.json` handles SPA routing and `/api/(.*)` proxy rewrites to `https://tylosolution.onrender.com/api/$1`.
- Environment Variables on Vercel:
  - `VITE_API_BASE_URL=https://tylosolution.onrender.com/api/v1` (also set in `frontend/.env.production`)
  - `VITE_RAZORPAY_KEY_ID=<razorpay_key_id>`

## 4. Razorpay Webhook Configuration
Configure Razorpay webhook endpoint:
- URL: `https://tylosolution.onrender.com/api/v1/payments/webhooks/razorpay`
- Secret: match `RAZORPAY_WEBHOOK_SECRET` on Render
- Events: `payment.captured`, `payment.failed`

## 5. Backup & Recovery
- Enable automated daily Point-in-Time Recovery (PITR) backups in Supabase PostgreSQL.
- Back up the persistent `/app/storage_data` disk on Render (`STORAGE_LOCAL_ROOT`).
- Periodically verify `pg_dump` restoration into a staging PostgreSQL instance and run `./tylosolution migrate`.
