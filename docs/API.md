# REST API Reference (`/api/v1`)

All responses use standard JSON envelopes:
- Success: `{"success": true, "data": ..., "message": "..."}`
- Error: `{"success": false, "error": {"code": "...", "message": "..."}}`

## Public & Auth Endpoints
- `GET /healthz`, `GET /api/v1/health`
- `GET /api/v1/public/cms`, `GET /api/v1/public/policies`, `POST /api/v1/public/contact`
- `GET /api/v1/internships`, `GET /api/v1/internships/:idOrSlug`
- `GET /api/v1/verify/:cid`, `GET /api/v1/verify/:cid/pdf`
- `POST /api/v1/auth/register`, `POST /api/v1/auth/login`, `POST /api/v1/auth/logout`, `POST /api/v1/auth/logout-all`, `GET /api/v1/auth/me`
- `POST /api/v1/auth/verify-email`, `POST /api/v1/auth/resend-verification`, `POST /api/v1/auth/forgot-password`, `POST /api/v1/auth/reset-password`, `POST /api/v1/auth/invitations/accept`

## Student Endpoints (`Role: STUDENT`)
- `GET/PATCH /students/me`, `POST /students/me/upload`
- `GET /students/me/applications`, `GET /students/me/internships`, `GET /students/me/progress`, `GET /students/me/assignments`, `GET /students/me/certificates`, `GET /students/me/module-progress`
- `POST /internships/:id/apply`, `GET /internships/:id/modules`, `GET /applications/:id/offer-letter`
- `POST /payments/orders`, `POST /payments/verify`, `GET /payments/me`, `GET /payments/:id/receipt`, `POST /payments/:id/refund-request`, `GET /payments/refunds/me`
- `GET /modules/:id`, `POST /modules/:id/access`, `POST /modules/:id/complete`
- `GET /assignments/:id`, `POST /assignments/:id/submissions`, `GET /assignments/:id/submissions/me`, `POST /submissions/:id/resubmit`
- `GET /certificates/:id/download`

## Evaluator Endpoints (`Role: EVALUATOR | ADMIN`, Assigned-Track Scoped)
- `GET /evaluator/tracks`, `GET /evaluator/tracks/:id/students`, `GET /evaluator/tracks/:id/assignments`, `GET /evaluator/tracks/:id/modules`, `GET /evaluator/tracks/:id/analytics`
- `GET /evaluator/submissions`, `POST /evaluator/submissions/:id/evaluate`
- `POST /evaluator/tracks/:id/modules`, `PATCH /evaluator/modules/:id`

## Admin Endpoints (`Role: ADMIN`)
- `GET /admin/analytics`, `GET/POST /admin/internships`, `PATCH /admin/internships/:id`
- `GET/POST /admin/tracks/:id/modules`, `PATCH /admin/modules/:id`
- `GET/POST /admin/tracks/:id/assignments`, `PATCH /admin/assignments/:id`
- `GET/POST /admin/evaluators`, `POST /admin/evaluators/:id/tracks`, `DELETE /admin/evaluators/:id/tracks/:trackId`
- `GET /admin/students`, `PATCH /admin/students/:id/status`, `GET /admin/students/:id/tracks/:trackId/progress`
- `GET /admin/applications`, `POST /admin/applications/:id/accept`, `POST /admin/applications/:id/reject`
- `GET /admin/submissions`, `PATCH /admin/evaluations/:id/override`
- `GET /admin/payments`, `GET /admin/refunds`, `POST /admin/refunds/:id/review`
- `GET /admin/certificates`, `GET/PUT /admin/certificates/config`, `POST /admin/certificates/issue`, `POST /admin/certificates/:id/revoke`, `GET /admin/certificates/:id/download`
- `PUT /admin/cms`, `PUT /admin/policies`, `GET /admin/enquiries`, `GET /admin/audit-logs`, `GET/PATCH /admin/data-requests`
