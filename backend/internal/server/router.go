package server

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/tylosolution/platform/internal/applications"
	"github.com/tylosolution/platform/internal/assignments"
	"github.com/tylosolution/platform/internal/audit"
	"github.com/tylosolution/platform/internal/auth"
	"github.com/tylosolution/platform/internal/certificates"
	"github.com/tylosolution/platform/internal/config"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
	"github.com/tylosolution/platform/internal/email"
	"github.com/tylosolution/platform/internal/evaluations"
	"github.com/tylosolution/platform/internal/httpx"
	"github.com/tylosolution/platform/internal/learning"
	"github.com/tylosolution/platform/internal/legal"
	"github.com/tylosolution/platform/internal/middleware"
	"github.com/tylosolution/platform/internal/payments"
	"github.com/tylosolution/platform/internal/scoring"
	"github.com/tylosolution/platform/internal/storage"
	"github.com/tylosolution/platform/internal/verification"
)

type App struct {
	Cfg      *config.Config
	Log      *slog.Logger
	Store    database.Store
	Storage  *storage.Adapter
	Mail     email.Sender
	Audit    *audit.Service
	Auth     *auth.Service
	Apps     *applications.Service
	Payments *payments.Service
	Learning *learning.Service
	Assign   *assignments.Service
	Evals    *evaluations.Service
	Scoring  *scoring.Service
	Certs    *certificates.Service
	Verify   *verification.Service
	Legal    *legal.Service
}

func NewApp(cfg *config.Config, log *slog.Logger, store database.Store, stor *storage.Adapter, mailSender email.Sender) *App {
	auditSvc := audit.NewService(store)
	scoreSvc := scoring.NewService(store)
	return &App{
		Cfg:      cfg,
		Log:      log,
		Store:    store,
		Storage:  stor,
		Mail:     mailSender,
		Audit:    auditSvc,
		Auth:     auth.NewService(store, cfg, mailSender, auditSvc),
		Apps:     applications.NewService(store, cfg, stor, mailSender, auditSvc),
		Payments: payments.NewService(store, cfg, stor, mailSender, auditSvc),
		Learning: learning.NewService(store),
		Assign:   assignments.NewService(store, stor, auditSvc),
		Evals:    evaluations.NewService(store, auditSvc),
		Scoring:  scoreSvc,
		Certs:    certificates.NewService(store, cfg, stor, scoreSvc, mailSender, auditSvc),
		Verify:   verification.NewService(store),
		Legal:    legal.NewService(store, auditSvc),
	}
}

func (a *App) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestIDAndLog(a.Log))
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.GzipCompression())
	r.Use(middleware.CORS(a.Cfg))
	r.Use(middleware.CSRFProtection())

	authLimiter := middleware.NewRateLimiter(20, time.Minute)
	paymentLimiter := middleware.NewRateLimiter(30, time.Minute)

	r.Get("/healthz", a.handleHealth)
	r.Get("/api/v1/health", a.handleHealth)

	r.Route("/api/v1", func(api chi.Router) {
		// Public endpoints (short edge/browser caching for fast storefront rendering)
		api.Group(func(pub chi.Router) {
			pub.Use(cacheControlPublic(60, 300))
			pub.Get("/public/cms", a.handlePublicCMS)
			pub.Get("/public/policies", a.handlePublicPolicies)
			pub.Get("/internships", a.handleListInternships)
			pub.Get("/internships/{idOrSlug}", a.handleGetInternship)
		})
		api.With(authLimiter.Middleware()).Post("/public/contact", a.handlePublicContact)
		api.Get("/verify/{cid}", a.handlePublicVerifyCID)
		api.Get("/verify/{cid}/pdf", a.handlePublicVerifyPDF)

		// Authentication endpoints (rate limited)
		api.Group(func(authGrp chi.Router) {
			authGrp.Use(authLimiter.Middleware())
			authGrp.Post("/auth/register", a.handleRegisterStudent)
			authGrp.Post("/auth/login", a.handleLogin)
			authGrp.Post("/auth/verify-email", a.handleVerifyEmail)
			authGrp.Post("/auth/resend-verification", a.handleResendVerification)
			authGrp.Post("/auth/forgot-password", a.handleForgotPassword)
			authGrp.Post("/auth/reset-password", a.handleResetPassword)
			authGrp.Post("/auth/invitations/accept", a.handleAcceptInvitation)
		})

		// Razorpay Webhook (HMAC verified, no user session)
		api.Post("/payments/webhooks/razorpay", a.handleRazorpayWebhook)

		// Authenticated session endpoints
		api.Group(func(authed chi.Router) {
			authed.Use(middleware.Authenticate(a.Store, a.Cfg))
			authed.Get("/auth/me", a.handleMe)
			authed.Post("/auth/logout", a.handleLogout)
			authed.Post("/auth/logout-all", a.handleLogoutAll)
			authed.Post("/legal/data-requests", a.handleCreateDataRequest)
			authed.Get("/legal/data-requests", a.handleListMyDataRequests)
			authed.Get("/files/download", a.handlePrivateFileDownload)

			// Student Routes
			authed.Group(func(stu chi.Router) {
				stu.Use(middleware.RequireRole(domain.RoleStudent))
				stu.Get("/students/me", a.handleGetStudentProfile)
				stu.Patch("/students/me", a.handleUpdateStudentProfile)
				stu.Post("/students/me/upload", a.handleStudentFileUpload)
				stu.Get("/students/me/applications", a.handleListMyApplications)
				stu.Get("/students/me/internships", a.handleListMyInternships)
				stu.Get("/students/me/progress", a.handleGetMyProgress)
				stu.Get("/students/me/assignments", a.handleListMyAssignments)
				stu.Get("/students/me/certificates", a.handleListMyCertificates)
				stu.Get("/students/me/module-progress", a.handleGetMyModuleProgress)

				stu.Post("/internships/{id}/apply", a.handleApplyInternship)
				stu.Get("/internships/{id}/modules", a.handleStudentTrackModules)
				stu.Get("/applications/{id}/offer-letter", a.handleDownloadOfferLetter)

				stu.With(paymentLimiter.Middleware()).Post("/payments/orders", a.handleCreatePaymentOrder)
				stu.With(paymentLimiter.Middleware()).Post("/payments/verify", a.handleVerifyPayment)
				stu.Get("/payments/me", a.handleListMyPayments)
				stu.Get("/payments/{id}/receipt", a.handleDownloadReceipt)
				stu.Post("/payments/{id}/refund-request", a.handleRequestRefund)
				stu.Get("/payments/refunds/me", a.handleListMyRefunds)
				stu.Post("/payments/complaints", a.handleRaisePaymentComplaint)
				stu.Get("/payments/complaints/me", a.handleListMyPaymentComplaints)

				stu.Get("/modules/{id}", a.handleGetModule)
				stu.Post("/modules/{id}/access", a.handleAccessModule)
				stu.Post("/modules/{id}/complete", a.handleCompleteModule)

				stu.Get("/assignments/{id}", a.handleGetAssignment)
				stu.Post("/assignments/{id}/submissions", a.handleSubmitAssignment)
				stu.Get("/assignments/{id}/submissions/me", a.handleListMyAssignmentSubmissions)
				stu.Post("/submissions/{id}/resubmit", a.handleResubmitAssignment)
				stu.Get("/certificates/{id}/download", a.handleStudentCertificateDownload)
			})

			// Evaluator Routes (Strict Assigned-Track Isolation)
			authed.Group(func(eval chi.Router) {
				eval.Use(middleware.RequireRole(domain.RoleEvaluator, domain.RoleAdmin))
				eval.Get("/evaluator/tracks", a.handleEvaluatorTracks)
				eval.Get("/evaluator/tracks/{id}/students", a.handleEvaluatorTrackStudents)
				eval.Get("/evaluator/tracks/{id}/assignments", a.handleEvaluatorTrackAssignments)
				eval.Get("/evaluator/tracks/{id}/modules", a.handleEvaluatorTrackModules)
				eval.Get("/evaluator/tracks/{id}/analytics", a.handleEvaluatorTrackAnalytics)
				eval.Get("/evaluator/submissions", a.handleEvaluatorSubmissions)
				eval.Post("/evaluator/submissions/{id}/evaluate", a.handleEvaluateSubmission)
				eval.Post("/evaluator/tracks/{id}/modules", a.handleEvaluatorCreateModule)
				eval.Patch("/evaluator/modules/{id}", a.handleEvaluatorUpdateModule)
			})

			// Admin Routes (Strict Admin-Only Isolation)
			authed.Group(func(adm chi.Router) {
				adm.Use(middleware.RequireRole(domain.RoleAdmin))
				adm.Get("/admin/analytics", a.handleAdminAnalytics)
				adm.Get("/admin/internships", a.handleAdminListInternships)
				adm.Post("/admin/internships", a.handleAdminCreateInternship)
				adm.Patch("/admin/internships/{id}", a.handleAdminUpdateInternship)
				adm.Get("/admin/tracks/{id}/modules", a.handleAdminTrackModules)
				adm.Post("/admin/tracks/{id}/modules", a.handleAdminCreateModule)
				adm.Patch("/admin/modules/{id}", a.handleAdminUpdateModule)
				adm.Get("/admin/tracks/{id}/assignments", a.handleAdminTrackAssignments)
				adm.Post("/admin/tracks/{id}/assignments", a.handleAdminCreateAssignment)
				adm.Patch("/admin/assignments/{id}", a.handleAdminUpdateAssignment)

				adm.Get("/admin/evaluators", a.handleAdminListEvaluators)
				adm.Post("/admin/evaluators", a.handleAdminCreateEvaluator)
				adm.Post("/admin/evaluators/{id}/resend-invite", a.handleAdminResendEvaluatorInvite)
				adm.Post("/admin/evaluators/{id}/tracks", a.handleAdminAssignEvaluatorTrack)
				adm.Delete("/admin/evaluators/{id}/tracks/{trackId}", a.handleAdminRevokeEvaluatorTrack)

				adm.Get("/admin/students", a.handleAdminListStudents)
				adm.Patch("/admin/students/{id}/status", a.handleAdminUpdateStudentStatus)
				adm.Get("/admin/students/{id}/tracks/{trackId}/progress", a.handleAdminStudentProgress)

				adm.Get("/admin/applications", a.handleAdminListApplications)
				adm.Post("/admin/applications/{id}/accept", a.handleAdminAcceptApplication)
				adm.Post("/admin/applications/{id}/reject", a.handleAdminRejectApplication)

				adm.Get("/admin/submissions", a.handleAdminListSubmissions)
				adm.Patch("/admin/evaluations/{id}/override", a.handleAdminOverrideEvaluation)

				adm.Get("/admin/payments", a.handleAdminListPayments)
				adm.Get("/admin/payment-complaints", a.handleAdminListPaymentComplaints)
				adm.Patch("/admin/payment-complaints/{id}", a.handleAdminUpdatePaymentComplaint)
				adm.Get("/admin/refunds", a.handleAdminListRefunds)
				adm.Post("/admin/refunds/{id}/review", a.handleAdminReviewRefund)

				adm.Get("/admin/certificates", a.handleAdminListCertificates)
				adm.Get("/admin/certificates/config", a.handleAdminGetCertConfig)
				adm.Put("/admin/certificates/config", a.handleAdminUpdateCertConfig)
				adm.Post("/admin/certificates/issue", a.handleAdminIssueCertificate)
				adm.Post("/admin/certificates/{id}/revoke", a.handleAdminRevokeCertificate)
				adm.Get("/admin/certificates/{id}/download", a.handleAdminCertificateDownload)

				adm.Put("/admin/cms", a.handleAdminUpsertCMS)
				adm.Put("/admin/policies", a.handleAdminUpsertPolicy)
				adm.Get("/admin/enquiries", a.handleAdminListEnquiries)
				adm.Get("/admin/audit-logs", a.handleAdminAuditLogs)
				adm.Get("/admin/data-requests", a.handleAdminListDataRequests)
				adm.Patch("/admin/data-requests/{id}", a.handleAdminUpdateDataRequest)
			})
		})
	})

	if a.Cfg.FrontendDistDir != "" {
		if info, err := os.Stat(a.Cfg.FrontendDistDir); err == nil && info.IsDir() {
			r.NotFound(spaHandler(a.Cfg.FrontendDistDir))
		}
	}

	return r
}

func cacheControlPublic(maxAge, swr int) func(http.Handler) http.Handler {
	val := "public, max-age=" + strconv.Itoa(maxAge) + ", stale-while-revalidate=" + strconv.Itoa(swr)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", val)
			next.ServeHTTP(w, r)
		})
	}
}

func spaHandler(distDir string) http.HandlerFunc {
	fs := http.FileServer(http.Dir(distDir))
	indexPath := filepath.Join(distDir, "index.html")
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "Endpoint not found")
			return
		}
		clean := strings.TrimPrefix(filepath.Clean(r.URL.Path), string(filepath.Separator))
		candidate := filepath.Join(distDir, clean)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			if strings.HasPrefix(r.URL.Path, "/assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "public, max-age=3600")
			}
			fs.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache, must-revalidate")
		http.ServeFile(w, r, indexPath)
	}
}

func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := a.Store.Ping(r.Context()); err != nil {
		httpx.Error(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database connection unavailable")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"status":    "healthy",
		"service":   "tylosolution-api",
		"timestamp": time.Now().UTC(),
	}, "Service healthy")
}
