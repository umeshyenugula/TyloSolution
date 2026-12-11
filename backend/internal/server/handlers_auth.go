package server

import (
	"errors"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/tylosolution/platform/internal/auth"
	"github.com/tylosolution/platform/internal/certificates"
	"github.com/tylosolution/platform/internal/database"
	"github.com/tylosolution/platform/internal/domain"
	"github.com/tylosolution/platform/internal/httpx"
	"github.com/tylosolution/platform/internal/middleware"
)

// Note: chi.Router has Post (not POST). Let's make sure router.go used Post everywhere — wait, let's check line 153 of router.go!
// We will fix adm.POST -> adm.Post right after writing handlers.

func (a *App) cookieSameSiteMode() http.SameSite {
	if strings.EqualFold(a.Cfg.CookieSameSite, "None") {
		return http.SameSiteNoneMode
	}
	if strings.EqualFold(a.Cfg.CookieSameSite, "Strict") {
		return http.SameSiteStrictMode
	}
	return http.SameSiteLaxMode
}

func (a *App) setCSRFCookie(w http.ResponseWriter, csrfTok string) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.CSRFCookieName,
		Value:    csrfTok,
		Path:     "/",
		HttpOnly: false,
		Secure:   a.Cfg.CookieSecure,
		SameSite: a.cookieSameSiteMode(),
		MaxAge:   int(a.Cfg.SessionTTL.Seconds()),
	})
	w.Header().Set(middleware.CSRFHeaderName, csrfTok)
}

func (a *App) setAuthCookies(w http.ResponseWriter, rawToken string) string {
	sameSite := a.cookieSameSiteMode()
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    rawToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   a.Cfg.CookieSecure,
		SameSite: sameSite,
		MaxAge:   int(a.Cfg.SessionTTL.Seconds()),
	})
	csrfTok, _ := auth.GenerateOpaqueToken()
	a.setCSRFCookie(w, csrfTok)
	return csrfTok
}

func (a *App) clearAuthCookies(w http.ResponseWriter) {
	sameSite := a.cookieSameSiteMode()
	for _, name := range []string{middleware.SessionCookieName, middleware.CSRFCookieName} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			HttpOnly: name == middleware.SessionCookieName,
			Secure:   a.Cfg.CookieSecure,
			SameSite: sameSite,
			MaxAge:   -1,
		})
	}
}

func (a *App) handleRegisterStudent(w http.ResponseWriter, r *http.Request) {
	var in auth.StudentRegisterInput
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid registration payload")
		return
	}
	res, err := a.Auth.RegisterStudent(r.Context(), in, middleware.ClientIP(r), r.UserAgent(), middleware.GetRequestID(r.Context()))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrEmailExists):
			httpx.Error(w, http.StatusConflict, "EMAIL_EXISTS", err.Error())
		case errors.Is(err, auth.ErrValidation):
			httpx.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		default:
			httpx.Error(w, http.StatusInternalServerError, "REGISTRATION_FAILED", "Could not register account")
		}
		return
	}
	httpx.JSON(w, http.StatusCreated, res, "Registration successful. Please verify your email address.")
}

func (a *App) handleVerifyEmail(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid verification request")
		return
	}
	if err := a.Auth.VerifyEmail(r.Context(), in.Token, middleware.ClientIP(r), middleware.GetRequestID(r.Context())); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_TOKEN", "Verification token is invalid or expired")
		return
	}
	httpx.JSON(w, http.StatusOK, nil, "Email verified successfully. You may now log in.")
}

func (a *App) handleResendVerification(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid payload")
		return
	}
	tok, _ := a.Auth.ResendVerification(r.Context(), in.Email)
	data := map[string]any{}
	if tok != "" {
		data["verification_token"] = tok
	}
	httpx.JSON(w, http.StatusOK, data, "If an unverified account matches that email, a verification link has been sent.")
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Portal   string `json:"portal"` // Optional: STUDENT | EVALUATOR | ADMIN
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid login payload")
		return
	}
	res, err := a.Auth.Login(r.Context(), in.Email, in.Password, in.Portal, middleware.ClientIP(r), r.UserAgent(), middleware.GetRequestID(r.Context()))
	if err != nil {
		if errors.Is(err, auth.ErrAccountInactive) {
			httpx.Error(w, http.StatusForbidden, "ACCOUNT_INACTIVE", "Account is pending email verification or suspended")
			return
		}
		httpx.Error(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
		return
	}
	csrfTok := a.setAuthCookies(w, res.RawToken)
	httpx.JSON(w, http.StatusOK, map[string]any{
		"user":         res.User,
		"display_name": res.DisplayName,
		"csrf_token":   csrfTok,
	}, "Login successful")
}

func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	s := middleware.CurrentSession(r.Context())
	if u != nil && s != nil {
		_ = a.Auth.Logout(r.Context(), s.ID, u.ID, string(u.Role), middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	}
	a.clearAuthCookies(w)
	httpx.JSON(w, http.StatusOK, nil, "Logged out successfully")
}

func (a *App) handleLogoutAll(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	if u != nil {
		_ = a.Auth.LogoutAll(r.Context(), u.ID, string(u.Role), middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	}
	a.clearAuthCookies(w)
	httpx.JSON(w, http.StatusOK, nil, "Logged out from all devices")
}

func (a *App) handleMe(w http.ResponseWriter, r *http.Request) {
	u := middleware.CurrentUser(r.Context())
	if u == nil {
		httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	csrfCookie, _ := r.Cookie(middleware.CSRFCookieName)
	csrfVal := ""
	if csrfCookie != nil && csrfCookie.Value != "" {
		csrfVal = csrfCookie.Value
		w.Header().Set(middleware.CSRFHeaderName, csrfVal)
	} else {
		csrfVal, _ = auth.GenerateOpaqueToken()
		a.setCSRFCookie(w, csrfVal)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"user":         u,
		"display_name": a.Auth.GetDisplayName(r.Context(), u),
		"csrf_token":   csrfVal,
	}, "Authenticated user")
}

func (a *App) handleForgotPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid payload")
		return
	}
	tok, _ := a.Auth.ForgotPassword(r.Context(), in.Email, middleware.ClientIP(r), middleware.GetRequestID(r.Context()))
	data := map[string]any{}
	if tok != "" {
		data["reset_token"] = tok
	}
	httpx.JSON(w, http.StatusOK, data, "If an account matches that email, password reset instructions have been sent.")
}

func (a *App) handleResetPassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token           string `json:"token"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirm_password"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid payload")
		return
	}
	if err := a.Auth.ResetPassword(r.Context(), in.Token, in.Password, in.ConfirmPassword, middleware.ClientIP(r), middleware.GetRequestID(r.Context())); err != nil {
		httpx.Error(w, http.StatusBadRequest, "RESET_FAILED", err.Error())
		return
	}
	a.clearAuthCookies(w)
	httpx.JSON(w, http.StatusOK, nil, "Password updated and existing sessions revoked.")
}

func (a *App) handleAcceptInvitation(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token           string `json:"token"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirm_password"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid payload")
		return
	}
	if err := a.Auth.AcceptEvaluatorInvite(r.Context(), in.Token, in.Password, in.ConfirmPassword, middleware.ClientIP(r), middleware.GetRequestID(r.Context())); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVITATION_INVALID", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, nil, "Account activated. You may now sign in via Officer Login.")
}

func (a *App) handleListInternships(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var f database.TrackFilter
	f.Domain = strings.TrimSpace(q.Get("domain"))
	f.Availability = strings.TrimSpace(q.Get("availability"))
	f.Search = strings.TrimSpace(q.Get("search"))
	if mp := q.Get("max_price"); mp != "" {
		if v, err := strconv.ParseInt(mp, 10, 64); err == nil {
			f.MaxPrice = &v
		}
	}
	if mw := q.Get("max_weeks"); mw != "" {
		if v, err := strconv.Atoi(mw); err == nil {
			f.MaxWeeks = &v
		}
	}
	tracks, err := a.Store.ListTracks(r.Context(), f)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "LIST_FAILED", "Could not retrieve internship tracks")
		return
	}
	httpx.JSON(w, http.StatusOK, tracks, "Internship tracks loaded")
}

func (a *App) handleGetInternship(w http.ResponseWriter, r *http.Request) {
	idOrSlug := chi.URLParam(r, "idOrSlug")
	tr, err := a.Store.GetTrackBySlug(r.Context(), idOrSlug)
	if err != nil {
		tr, err = a.Store.GetTrackByID(r.Context(), idOrSlug)
	}
	if err != nil || tr.Status == domain.TrackDraft || tr.Status == domain.TrackArchived {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "Internship track not found")
		return
	}
	mods, _ := a.Store.ListModulesByTrack(r.Context(), tr.ID, false)
	if mods == nil {
		mods = []domain.CourseModule{}
	}
	assigns, _ := a.Store.ListAssignmentsByTrack(r.Context(), tr.ID, false)
	if assigns == nil {
		assigns = []domain.Assignment{}
	}
	// Strip private keys and gated learning content before public return
	for i := range mods {
		mods[i].Resources = nil
		mods[i].ContentHTML = ""
	}
	for i := range assigns {
		assigns[i].ReferenceMaterialKey = ""
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"track":       tr,
		"modules":     mods,
		"assignments": assigns,
	}, "Internship details loaded")
}

func (a *App) handlePublicVerifyCID(w http.ResponseWriter, r *http.Request) {
	cid := chi.URLParam(r, "cid")
	view, err := a.Verify.VerifyCID(r.Context(), cid, middleware.ClientIP(r), r.UserAgent())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "VERIFY_ERROR", "Verification check failed")
		return
	}
	if view.Status == domain.CertNotFound {
		httpx.JSON(w, http.StatusNotFound, view, "Certificate not found")
		return
	}
	httpx.JSON(w, http.StatusOK, view, "Certificate verification completed")
}

func (a *App) handlePublicVerifyPDF(w http.ResponseWriter, r *http.Request) {
	cid := strings.ToUpper(strings.TrimSpace(chi.URLParam(r, "cid")))
	cert, err := a.Store.GetCertificateByCID(r.Context(), cid)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "Certificate not found")
		return
	}
	pdfBytes, err := certificates.RenderCertificatePDF(cert)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "PDF_ERROR", "Could not generate certificate PDF")
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "inline; filename=\""+cert.CID+".pdf\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
}

func (a *App) handlePublicCMS(w http.ResponseWriter, r *http.Request) {
	items, err := a.Store.ListCMSContents(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "CMS_ERROR", "Failed to load public content")
		return
	}
	var pub []domain.CMSContent
	for _, it := range items {
		if it.IsPublished {
			pub = append(pub, it)
		}
	}
	httpx.JSON(w, http.StatusOK, pub, "Public content loaded")
}

func (a *App) handlePublicPolicies(w http.ResponseWriter, r *http.Request) {
	policies, err := a.Store.ListActivePolicies(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "POLICIES_ERROR", "Failed to load legal policies")
		return
	}
	httpx.JSON(w, http.StatusOK, policies, "Policies loaded")
}

func (a *App) handlePublicContact(w http.ResponseWriter, r *http.Request) {
	var in struct {
		FullName string `json:"full_name"`
		Email    string `json:"email"`
		Phone    string `json:"phone"`
		Subject  string `json:"subject"`
		Message  string `json:"message"`
	}
	if err := httpx.DecodeJSON(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid enquiry payload")
		return
	}
	if strings.TrimSpace(in.FullName) == "" || strings.TrimSpace(in.Subject) == "" || strings.TrimSpace(in.Message) == "" {
		httpx.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Name, subject, and message are required")
		return
	}
	if _, err := mail.ParseAddress(strings.TrimSpace(in.Email)); err != nil {
		httpx.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Valid email address is required")
		return
	}
	created, err := a.Store.CreateContactEnquiry(r.Context(), domain.ContactEnquiry{
		ID:        uuid.NewString(),
		FullName:  strings.TrimSpace(in.FullName),
		Email:     strings.TrimSpace(in.Email),
		Phone:     strings.TrimSpace(in.Phone),
		Subject:   strings.TrimSpace(in.Subject),
		Message:   strings.TrimSpace(in.Message),
		Status:    "NEW",
		CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "ENQUIRY_FAILED", "Could not submit enquiry")
		return
	}
	httpx.JSON(w, http.StatusCreated, created, "Thank you. Your enquiry has been recorded.")
}
