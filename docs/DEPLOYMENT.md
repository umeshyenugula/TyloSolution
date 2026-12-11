# Deployment & Operations Guide

## 1. Supabase PostgreSQL Setup (Database Only)
1. Provision a Supabase project and copy the direct PostgreSQL connection string (`DATABASE_URL`).
2. Do **not** configure or use Supabase Auth.
3. Run migrations and bootstrap the first administrator:
```bash
./tylosolution migrate
./tylosolution admin create --email admin@yourdomain.com --name "Platform Admin" --password "<strong-password>"
```

## 2. Backend Hosting (Render / Container)
Build using `backend/Dockerfile` and configure production environment variables:
- `APP_ENV=production`
- `COOKIE_SECURE=true`
- `FRONTEND_ORIGIN=https://yourdomain.com`
- `PUBLIC_VERIFY_BASE_URL=https://yourdomain.com/verify`
- `DATABASE_URL=<supabase-postgres-dsn>`
- `SESSION_SECRET=<64-hex-chars>`, `CSRF_SECRET=<64-hex-chars>`
- `RAZORPAY_KEY_ID`, `RAZORPAY_KEY_SECRET`, `RAZORPAY_WEBHOOK_SECRET`
- `EMAIL_PROVIDER=resend`, `RESEND_API_KEY`, `EMAIL_FROM`
- `STORAGE_LOCAL_ROOT` (persistent volume for uploaded student resumes & assignment files; Offer Letters & Certificates are generated dynamically)

## 3. Frontend Hosting (Vercel)
- Root Directory: `frontend`
- Build Command: `npm run build`
- Output Directory: `dist`
- Routing: `frontend/vercel.json` handles SPA rewrites.
- Set `VITE_API_BASE_URL=https://api.yourdomain.com/api/v1` and `VITE_RAZORPAY_KEY_ID=<live_key>`.

## 4. Backup & Recovery
- Enable automated daily Point-in-Time Recovery (PITR) backups in Supabase PostgreSQL.
- Back up the persistent `STORAGE_LOCAL_ROOT` directory (student resumes and assignment submission files). Offer Letters and Certificates are dynamically rendered from database records.
- Periodically verify `pg_dump` restoration into a staging PostgreSQL instance and run `./tylosolution migrate` cleanly.
