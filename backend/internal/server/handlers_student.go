package server

import (
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/tylosolution/platform/internal/applications"
	"github.com/tylosolution/platform/internal/assignments"
	"github.com/tylosolution/platform/internal/certificates"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
	"github.com/tylosolution/platform/internal/httpx"
	"github.com/tylosolution/platform/internal/learning"
	"github.com/tylosolution/platform/internal/middleware"
	"github.com/tylosolution/platform/internal/payments"
	"github.com/tylosolution/platform/internal/storage"
)

func (a *App) handleGetStudentProfile(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	p, err := a.Store.GetStudentProfile(r.Context(), u.ID)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "PROFILE_NOT_FOUND", "Student profile not found")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"user":    u,
		"profile": p,
	}, "Profile loaded")
}

func (a *App) handleUpdateStudentProfile(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	existing, err := a.Store.GetStudentProfile(r.Context(), u.ID)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "PROFILE_NOT_FOUND", "Student profile not found")
		return
	}
	var in struct {
		FullName       string `json:"full_name"`
		Phone          string `json:"phone"`
		College        string `json:"college"`
		Degree         string `json:"degree"`
		Department     string `json:"department"`
		AcademicYear   string `json:"academic_year"`
		GraduationYear int    `json:"graduation_year"`
		Country        string `json:"country"`
		State          string `json:"state"`
		City           string `json:"city"`
		LinkedInURL    string `json:"linkedin_url"`
		GitHubURL      string `json:"github_url"`
		PortfolioURL   string `json:"portfolio_url"`
		Bio            string `json:"bio"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid profile update payload")
		return
	}
	if strings.TrimSpace(in.FullName) != "" {
		existing.FullName = strings.TrimSpace(in.FullName)
	}
	if strings.TrimSpace(in.Phone) != "" {
		existing.Phone = strings.TrimSpace(in.Phone)
	}
	if strings.TrimSpace(in.College) != "" {
		existing.College = strings.TrimSpace(in.College)
	}
	if strings.TrimSpace(in.Degree) != "" {
		existing.Degree = strings.TrimSpace(in.Degree)
	}
	if strings.TrimSpace(in.Department) != "" {
		existing.Department = strings.TrimSpace(in.Department)
	}
	if strings.TrimSpace(in.AcademicYear) != "" {
		existing.AcademicYear = strings.TrimSpace(in.AcademicYear)
	}
	if in.GraduationYear >= 1980 && in.GraduationYear <= 2100 {
		existing.GraduationYear = in.GraduationYear
	}
	if strings.TrimSpace(in.Country) != "" {
		existing.Country = strings.TrimSpace(in.Country)
	}
	if strings.TrimSpace(in.State) != "" {
		existing.State = strings.TrimSpace(in.State)
	}
	if strings.TrimSpace(in.City) != "" {
		existing.City = strings.TrimSpace(in.City)
	}
	existing.LinkedInURL = strings.TrimSpace(in.LinkedInURL)
	existing.GitHubURL = strings.TrimSpace(in.GitHubURL)
	existing.PortfolioURL = strings.TrimSpace(in.PortfolioURL)
	existing.Bio = strings.TrimSpace(in.Bio)

	if err := a.Store.UpdateStudentProfile(r.Context(), *existing); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "UPDATE_FAILED", "Could not update profile")
		return
	}
	httpx.JSON(w, http.StatusOK, existing, "Profile updated")
}

func (a *App) handleStudentFileUpload(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	if err := r.ParseMultipartForm(a.Cfg.MaxUploadBytes); err != nil {
		httpx.Error(w, http.StatusBadRequest, "UPLOAD_ERROR", "File too large or invalid multipart request")
		return
	}
	kind := r.FormValue("kind") // resume | photo
	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "FILE_MISSING", "No file uploaded")
		return
	}
	defer file.Close()
	data, err := storage.ReadUpload(file, a.Cfg.MaxUploadBytes)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "UPLOAD_ERROR", err.Error())
		return
	}
	allowed := []string{"pdf", "docx"}
	if kind == "photo" {
		allowed = []string{"png", "jpg", "jpeg"}
	}
	key, mime, sum, err := a.Storage.ValidateAndPut("student_"+kind, header.Filename, data, allowed, a.Cfg.MaxUploadBytes)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_FILE", err.Error())
		return
	}
	_ = a.Store.SaveFileMetadata(r.Context(), key, u.ID, kind, header.Filename, mime, int64(len(data)), sum, true)

	profile, err := a.Store.GetStudentProfile(r.Context(), u.ID)
	if err == nil {
		if kind == "photo" {
			profile.ProfileImage = key
		} else {
			profile.ResumePath = key
		}
		_ = a.Store.UpdateStudentProfile(r.Context(), *profile)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"storage_key": key, "kind": kind}, "File uploaded securely")
}

func (a *App) handleApplyInternship(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	trackID := chi.URLParam(r, "id")
	var in applications.ApplyInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid application payload")
		return
	}
	app, err := a.Apps.Apply(r.Context(), u.ID, trackID, in, middleware.ClientIP(r), r.UserAgent(), middleware.GetRequestID(r.Context()))
	if err != nil {
		switch {
		case errors.Is(err, applications.ErrDuplicateApplication):
			httpx.Error(w, http.StatusConflict, "DUPLICATE_APPLICATION", err.Error())
		case errors.Is(err, applications.ErrEligibilityRequired), errors.Is(err, applications.ErrTrackNotOpen):
			httpx.Error(w, http.StatusBadRequest, "APPLICATION_INVALID", err.Error())
		case errors.Is(err, database.ErrNotFound):
			httpx.Error(w, http.StatusNotFound, "TRACK_NOT_FOUND", "Internship track not found")
		default:
			httpx.Error(w, http.StatusInternalServerError, "APPLY_FAILED", "Could not submit application")
		}
		return
	}
	httpx.JSON(w, http.StatusCreated, app, "Application submitted")
}

func (a *App) handleListMyApplications(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	apps, err := a.Store.ListStudentApplications(r.Context(), u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load applications")
		return
	}
	httpx.JSON(w, http.StatusOK, apps, "Applications loaded")
}

func (a *App) handleListMyInternships(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	apps, err := a.Store.ListStudentApplications(r.Context(), u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load internships")
		return
	}
	active := []map[string]any{}
	for _, app := range apps {
		if app.Status == domain.AppAccepted {
			tr, err := a.Store.GetTrackByID(r.Context(), app.TrackID)
			if err != nil {
				continue
			}
			score, _ := a.Scoring.ComputeStudentTrackScore(r.Context(), u.ID, tr.ID)
			ol, _ := a.Store.GetOfferLetterByApplication(r.Context(), app.ID)
			active = append(active, map[string]any{
				"application":  app,
				"track":        tr,
				"score":        score,
				"offer_letter": ol,
			})
		}
	}
	httpx.JSON(w, http.StatusOK, active, "Active internships loaded")
}

func (a *App) handleGetMyProgress(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	apps, err := a.Store.ListStudentApplications(r.Context(), u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "PROGRESS_ERROR", "Failed to load progress")
		return
	}
	summaries := []*domain.ScoreSummary{}
	for _, app := range apps {
		if app.Status == domain.AppAccepted {
			if sum, err := a.Scoring.ComputeStudentTrackScore(r.Context(), u.ID, app.TrackID); err == nil {
				summaries = append(summaries, sum)
			}
		}
	}
	httpx.JSON(w, http.StatusOK, summaries, "Progress summary computed")
}

func (a *App) handleListMyAssignments(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	apps, err := a.Store.ListStudentApplications(r.Context(), u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load assignments")
		return
	}
	items := []map[string]any{}
	for _, app := range apps {
		if app.Status != domain.AppAccepted {
			continue
		}
		assigns, _ := a.Store.ListAssignmentsByTrack(r.Context(), app.TrackID, false)
		for _, asgn := range assigns {
			subs, _ := a.Store.ListStudentSubmissions(r.Context(), u.ID, asgn.ID)
			if subs == nil {
				subs = []domain.AssignmentSubmission{}
			}
			eval, _ := a.Store.GetOfficialEvaluation(r.Context(), asgn.ID, u.ID)
			items = append(items, map[string]any{
				"assignment":  asgn,
				"track_title": app.TrackTitle,
				"submissions": subs,
				"evaluation":  eval,
			})
		}
	}
	httpx.JSON(w, http.StatusOK, items, "Assignments loaded")
}

func (a *App) handleDownloadOfferLetter(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	appID := chi.URLParam(r, "id")
	app, err := a.Store.GetApplicationByID(r.Context(), appID)
	if err != nil || app.StudentID != u.ID {
		httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "Offer letter access denied")
		return
	}
	if app.Status != domain.AppAccepted {
		httpx.Error(w, http.StatusForbidden, "NOT_ACCEPTED", "Offer letter is only available to accepted students")
		return
	}
	ol, err := a.Store.GetOfferLetterByApplication(r.Context(), appID)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "Offer letter not generated yet")
		return
	}
	track, err := a.Store.GetTrackByID(r.Context(), app.TrackID)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "TRACK_NOT_FOUND", "Internship track not found")
		return
	}
	studentName := app.StudentName
	if prof, pErr := a.Store.GetStudentProfile(r.Context(), app.StudentID); pErr == nil && prof.FullName != "" {
		studentName = prof.FullName
	}
	data, err := applications.RenderOfferLetterPDF(ol.OfferReference, studentName, track, ol.IssuedAt)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "PDF_ERROR", "Could not render offer letter PDF")
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+ol.OfferReference+".pdf\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (a *App) handleCreatePaymentOrder(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	var in payments.CreateOrderInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid payment order request")
		return
	}
	res, err := a.Payments.CreateOrder(r.Context(), u.ID, in, middleware.ClientIP(r), r.UserAgent(), middleware.GetRequestID(r.Context()))
	if err != nil {
		switch {
		case errors.Is(err, payments.ErrConsentRequired), errors.Is(err, payments.ErrAmountMismatch):
			httpx.Error(w, http.StatusBadRequest, "PAYMENT_VALIDATION", err.Error())
		default:
			httpx.Error(w, http.StatusBadRequest, "ORDER_FAILED", err.Error())
		}
		return
	}
	httpx.JSON(w, http.StatusCreated, res, "Payment order created")
}

func (a *App) handleVerifyPayment(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	var in payments.VerifyPaymentInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid payment verification payload")
		return
	}
	tx, err := a.Payments.VerifyPaymentSignature(r.Context(), u.ID, in, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		if errors.Is(err, payments.ErrInvalidSignature) {
			httpx.Error(w, http.StatusBadRequest, "INVALID_SIGNATURE", err.Error())
			return
		}
		if errors.Is(err, payments.ErrDuplicateTransaction) {
			httpx.JSON(w, http.StatusOK, tx, "Payment already verified")
			return
		}
		httpx.Error(w, http.StatusBadRequest, "VERIFY_FAILED", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, tx, "Payment verified successfully")
}

func (a *App) handleRazorpayWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "READ_ERROR", "Unable to read webhook body")
		return
	}
	sig := r.Header.Get("X-Razorpay-Signature")
	eventID := r.Header.Get("X-Razorpay-Event-Id")
	if err := a.Payments.ProcessWebhook(r.Context(), body, sig, eventID, middleware.ClientIP(r), middleware.GetRequestID(r.Context())); err != nil {
		if errors.Is(err, payments.ErrInvalidSignature) {
			httpx.Error(w, http.StatusUnauthorized, "WEBHOOK_INVALID", "Webhook signature verification failed")
			return
		}
		httpx.Error(w, http.StatusServiceUnavailable, "WEBHOOK_PROCESSING_FAILED", "Webhook could not be processed; Razorpay may retry")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"processed": true}, "Webhook processed")
}

func (a *App) handleListMyPayments(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	list, err := a.Store.ListStudentPayments(r.Context(), u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Could not fetch payment history")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Payment history loaded")
}

func (a *App) handleDownloadReceipt(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	orderID := chi.URLParam(r, "id")
	ord, err := a.Store.GetPaymentOrderByID(r.Context(), orderID)
	if err != nil || ord.StudentID != u.ID {
		httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "Receipt unavailable")
		return
	}
	tx, err := a.Store.GetPaymentTransactionByOrderID(r.Context(), ord.ID)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "NO_TRANSACTION", "No verified payment transaction found for this order")
		return
	}
	p, _ := a.Store.GetStudentProfile(r.Context(), u.ID)
	tr, _ := a.Store.GetTrackByID(r.Context(), ord.TrackID)
	studentName, trackTitle := u.Email, ord.TrackID
	if p != nil {
		studentName = p.FullName
	}
	if tr != nil {
		trackTitle = tr.Title
	}
	pdfBytes, err := a.Payments.GenerateReceiptPDF(ord, tx, studentName, trackTitle)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "PDF_ERROR", "Could not generate receipt PDF")
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+ord.ReceiptNumber+".pdf\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
}

func (a *App) handleRequestRefund(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	txID := chi.URLParam(r, "id")
	var in struct {
		Reason string `json:"reason"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid refund request")
		return
	}
	rr, err := a.Payments.RequestRefund(r.Context(), u.ID, txID, in.Reason, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "REFUND_ERROR", err.Error())
		return
	}
	httpx.JSON(w, http.StatusCreated, rr, "Refund request submitted")
}

func (a *App) handleListMyRefunds(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	list, err := a.Store.ListRefundRequests(r.Context(), u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Could not load refunds")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Refund requests loaded")
}

func (a *App) handleRaisePaymentComplaint(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	var in payments.RaiseComplaintInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid payment complaint payload")
		return
	}
	c, err := a.Payments.RaiseComplaint(r.Context(), u.ID, in, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		status := http.StatusBadRequest
		if strings.HasPrefix(err.Error(), "forbidden:") {
			status = http.StatusForbidden
		}
		httpx.Error(w, status, "COMPLAINT_ERROR", err.Error())
		return
	}
	httpx.JSON(w, http.StatusCreated, c, "Payment complaint raised")
}

func (a *App) handleListMyPaymentComplaints(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	list, err := a.Store.ListPaymentComplaints(r.Context(), u.ID, "")
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Could not load payment complaints")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Payment complaints loaded")
}

func (a *App) handleStudentTrackModules(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	trackID := chi.URLParam(r, "id")
	mods, err := a.Learning.ListStudentModules(r.Context(), u.ID, trackID)
	if err != nil {
		httpx.Error(w, http.StatusForbidden, "NOT_ENROLLED", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, mods, "Modules loaded")
}

func (a *App) handleGetModule(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	modID := chi.URLParam(r, "id")
	mod, mp, err := a.Learning.AccessModule(r.Context(), u.ID, modID)
	if err != nil {
		if errors.Is(err, learning.ErrModuleLocked) || errors.Is(err, learning.ErrNotEnrolled) {
			httpx.Error(w, http.StatusForbidden, "ACCESS_DENIED", err.Error())
			return
		}
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "Module not found")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"module": mod, "progress": mp}, "Module loaded")
}

func (a *App) handleAccessModule(w http.ResponseWriter, r *http.Request) {
	a.handleGetModule(w, r)
}

func (a *App) handleCompleteModule(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	modID := chi.URLParam(r, "id")
	mp, err := a.Learning.CompleteModule(r.Context(), u.ID, modID)
	if err != nil {
		if errors.Is(err, learning.ErrModuleLocked) || errors.Is(err, learning.ErrNotEnrolled) {
			httpx.Error(w, http.StatusForbidden, "ACCESS_DENIED", err.Error())
			return
		}
		httpx.Error(w, http.StatusBadRequest, "COMPLETE_FAILED", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, mp, "Module marked as completed")
}

func (a *App) handleGetMyModuleProgress(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	trackID := r.URL.Query().Get("track_id")
	list, err := a.Store.ListModuleProgress(r.Context(), u.ID, trackID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to load module progress")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Module progress loaded")
}

func (a *App) handleGetAssignment(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	id := chi.URLParam(r, "id")
	asgn, err := a.Store.GetAssignmentByID(r.Context(), id)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "Assignment not found")
		return
	}
	if err := a.Learning.EnsureStudentEnrolled(r.Context(), u.ID, asgn.TrackID); err != nil {
		httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "Not enrolled in this track")
		return
	}
	subs, _ := a.Store.ListStudentSubmissions(r.Context(), u.ID, id)
	eval, _ := a.Store.GetOfficialEvaluation(r.Context(), id, u.ID)
	hist, _ := a.Store.ListEvaluationHistory(r.Context(), id, u.ID)
	httpx.JSON(w, http.StatusOK, map[string]any{
		"assignment":  asgn,
		"submissions": subs,
		"evaluation":  eval,
		"history":     hist,
	}, "Assignment loaded")
}

func (a *App) handleSubmitAssignment(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	assignID := chi.URLParam(r, "id")
	a.processAssignmentSubmission(w, r, u.ID, assignID)
}

func (a *App) handleResubmitAssignment(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	subID := chi.URLParam(r, "id")
	prev, err := a.Store.GetSubmissionByID(r.Context(), subID)
	if err != nil || prev.StudentID != u.ID {
		httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "Submission not accessible")
		return
	}
	a.processAssignmentSubmission(w, r, u.ID, prev.AssignmentID)
}

func (a *App) processAssignmentSubmission(w http.ResponseWriter, r *http.Request, studentID, assignID string) {
	ct := r.Header.Get("Content-Type")
	var description, submissionURL string
	var files []assignments.UploadedFile

	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(a.Cfg.MaxUploadBytes); err != nil {
			httpx.Error(w, http.StatusBadRequest, "UPLOAD_ERROR", "Invalid multipart payload or file too large")
			return
		}
		description = r.FormValue("description")
		submissionURL = r.FormValue("submission_url")
		if file, header, err := r.FormFile("file"); err == nil {
			defer file.Close()
			data, rErr := storage.ReadUpload(file, a.Cfg.MaxUploadBytes)
			if rErr != nil {
				httpx.Error(w, http.StatusBadRequest, "UPLOAD_ERROR", rErr.Error())
				return
			}
			files = append(files, assignments.UploadedFile{Filename: header.Filename, Data: data})
		}
	} else {
		var in struct {
			Description   string `json:"description"`
			SubmissionURL string `json:"submission_url"`
		}
		if err := httpx.DecodeJSON(r, &in); err != nil {
			httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid submission payload")
			return
		}
		description = in.Description
		submissionURL = in.SubmissionURL
	}

	sub, err := a.Assign.Submit(r.Context(), studentID, assignID, description, submissionURL, files, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "SUBMISSION_FAILED", err.Error())
		return
	}
	httpx.JSON(w, http.StatusCreated, sub, "Assignment submitted")
}

func (a *App) handleListMyAssignmentSubmissions(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	assignID := chi.URLParam(r, "id")
	subs, err := a.Store.ListStudentSubmissions(r.Context(), u.ID, assignID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Could not list submissions")
		return
	}
	httpx.JSON(w, http.StatusOK, subs, "Submissions loaded")
}

func (a *App) handleListMyCertificates(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	certs, err := a.Store.ListStudentCertificates(r.Context(), u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Could not load certificates")
		return
	}
	httpx.JSON(w, http.StatusOK, certs, "Certificates loaded")
}

func (a *App) handleStudentCertificateDownload(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	certID := chi.URLParam(r, "id")
	cert, err := a.Store.GetCertificateByID(r.Context(), certID)
	if err != nil || cert.StudentID != u.ID {
		httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "Certificate access denied")
		return
	}
	data, err := certificates.RenderCertificatePDF(cert)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "PDF_ERROR", "Could not render certificate PDF")
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+cert.CID+".pdf\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (a *App) handleCreateDataRequest(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	var in struct {
		RequestType string `json:"request_type"`
		Details     string `json:"details"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request")
		return
	}
	req, err := a.Legal.SubmitDataRequest(r.Context(), u.ID, in.RequestType, in.Details, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	httpx.JSON(w, http.StatusCreated, req, "Data request recorded")
}

func (a *App) handleListMyDataRequests(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	list, err := a.Store.ListDataAccessRequests(r.Context(), u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Could not load requests")
		return
	}
	httpx.JSON(w, http.StatusOK, list, "Data requests loaded")
}

func (a *App) handlePrivateFileDownload(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	key := r.URL.Query().Get("key")
	fm, err := a.Store.GetFileMetadata(r.Context(), key)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "File not found")
		return
	}
	authorized := u.Role == domain.RoleAdmin || fm.OwnerID == u.ID
	if !authorized && u.Role == domain.RoleEvaluator && fm.Category == "submission" {
		// Check if evaluator is assigned to the track of any submission referencing this key
		tracks, _ := a.Store.ListEvaluatorTracks(r.Context(), u.ID)
		for _, tv := range tracks {
			subs, _ := a.Store.ListTrackSubmissions(r.Context(), tv.Track.ID)
			for _, sub := range subs {
				for _, sf := range sub.Files {
					if sf.StorageKey == key {
						authorized = true
						break
					}
				}
			}
		}
	}
	if !authorized {
		httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "Not authorized to download this private document")
		return
	}
	data, err := a.Storage.Get(key)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "FILE_MISSING", "Stored object missing")
		return
	}
	w.Header().Set("Content-Type", fm.MimeType)
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filepath.Base(fm.OriginalFilename)+"\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// Keep unused time import guard
var _ = time.Now
