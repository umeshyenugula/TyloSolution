package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tylosolution/platform/internal/domain"
)

// PgStore implements Store backed by PostgreSQL (Supabase PostgreSQL / pgxpool).
type PgStore struct {
	pool *pgxpool.Pool
}

// NewPgStore creates a PostgreSQL-backed store.
func NewPgStore(pool *pgxpool.Pool) *PgStore {
	return &PgStore{pool: pool}
}

func (s *PgStore) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (s *PgStore) CreateStudentUser(ctx context.Context, u domain.User, p domain.StudentProfile) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, role, account_status, email_verified_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, u.ID, strings.ToLower(u.Email), u.PasswordHash, u.Role, u.AccountStatus, u.EmailVerifiedAt, u.CreatedAt, u.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO student_profiles (
			user_id, full_name, phone, college, degree, department, academic_year,
			graduation_year, country, state, city, profile_image, resume_path,
			linkedin_url, github_url, portfolio_url, bio, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
	`, p.UserID, p.FullName, p.Phone, p.College, p.Degree, p.Department, p.AcademicYear,
		p.GraduationYear, p.Country, p.State, p.City, p.ProfileImage, p.ResumePath,
		p.LinkedInURL, p.GitHubURL, p.PortfolioURL, p.Bio, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *PgStore) CreateEvaluatorUser(ctx context.Context, u domain.User, p domain.EvaluatorProfile, inv domain.OneTimeToken) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, role, account_status, created_at, updated_at)
		VALUES ($1, $2, $3, 'EVALUATOR', $4, $5, $6)
	`, u.ID, strings.ToLower(u.Email), u.PasswordHash, u.AccountStatus, u.CreatedAt, u.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO evaluator_profiles (user_id, full_name, phone, designation, bio, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, p.UserID, p.FullName, p.Phone, p.Designation, p.Bio, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO account_invitations (id, user_id, email, role, token_hash, invited_by, expires_at, created_at)
		VALUES ($1, $2, $3, 'EVALUATOR', $4, $5, $6, $7)
	`, inv.ID, inv.UserID, strings.ToLower(inv.Email), inv.TokenHash, inv.InvitedBy, inv.ExpiresAt, inv.CreatedAt)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *PgStore) CreateAdminUser(ctx context.Context, u domain.User, p domain.AdminProfile) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, role, account_status, email_verified_at, created_at, updated_at)
		VALUES ($1, $2, $3, 'ADMIN', $4, $5, $6, $7)
	`, u.ID, strings.ToLower(u.Email), u.PasswordHash, u.AccountStatus, u.EmailVerifiedAt, u.CreatedAt, u.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrConflict
		}
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO admin_profiles (user_id, full_name, designation, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
	`, p.UserID, p.FullName, p.Designation, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *PgStore) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	var u domain.User
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, password_hash, role, account_status, email_verified_at, created_at, updated_at
		FROM users WHERE LOWER(email) = LOWER($1)
	`, strings.TrimSpace(email)).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.AccountStatus, &u.EmailVerifiedAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *PgStore) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	var u domain.User
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, password_hash, role, account_status, email_verified_at, created_at, updated_at
		FROM users WHERE id = $1
	`, id).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.AccountStatus, &u.EmailVerifiedAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *PgStore) UpdateUserPassword(ctx context.Context, userID, passwordHash string) error {
	ct, err := s.pool.Exec(ctx, `UPDATE users SET password_hash = $1, updated_at = NOW() WHERE id = $2`, passwordHash, userID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PgStore) ActivateUserAndVerifyEmail(ctx context.Context, userID string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE users
		SET account_status = 'ACTIVE', email_verified_at = COALESCE(email_verified_at, NOW()), updated_at = NOW()
		WHERE id = $1
	`, userID)
	return err
}

func (s *PgStore) UpdateUserStatus(ctx context.Context, userID string, status domain.AccountStatus) error {
	ct, err := s.pool.Exec(ctx, `UPDATE users SET account_status = $1, updated_at = NOW() WHERE id = $2`, status, userID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PgStore) GetStudentProfile(ctx context.Context, userID string) (*domain.StudentProfile, error) {
	var p domain.StudentProfile
	err := s.pool.QueryRow(ctx, `
		SELECT user_id, full_name, phone, college, degree, department, academic_year,
		       graduation_year, country, state, city, COALESCE(profile_image,''), COALESCE(resume_path,''),
		       COALESCE(linkedin_url,''), COALESCE(github_url,''), COALESCE(portfolio_url,''), COALESCE(bio,''),
		       created_at, updated_at
		FROM student_profiles WHERE user_id = $1
	`, userID).Scan(
		&p.UserID, &p.FullName, &p.Phone, &p.College, &p.Degree, &p.Department, &p.AcademicYear,
		&p.GraduationYear, &p.Country, &p.State, &p.City, &p.ProfileImage, &p.ResumePath,
		&p.LinkedInURL, &p.GitHubURL, &p.PortfolioURL, &p.Bio, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &p, err
}

func (s *PgStore) UpdateStudentProfile(ctx context.Context, p domain.StudentProfile) error {
	ct, err := s.pool.Exec(ctx, `
		UPDATE student_profiles SET
			full_name=$2, phone=$3, college=$4, degree=$5, department=$6, academic_year=$7,
			graduation_year=$8, country=$9, state=$10, city=$11,
			profile_image=COALESCE(NULLIF($12,''), profile_image),
			resume_path=COALESCE(NULLIF($13,''), resume_path),
			linkedin_url=$14, github_url=$15, portfolio_url=$16, bio=$17, updated_at=NOW()
		WHERE user_id=$1
	`, p.UserID, p.FullName, p.Phone, p.College, p.Degree, p.Department, p.AcademicYear,
		p.GraduationYear, p.Country, p.State, p.City, p.ProfileImage, p.ResumePath,
		p.LinkedInURL, p.GitHubURL, p.PortfolioURL, p.Bio)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PgStore) ListStudents(ctx context.Context, search, trackID string) ([]StudentSummary, error) {
	list, _, err := s.ListStudentsPaged(ctx, search, trackID, 50, 0)
	return list, err
}

func (s *PgStore) ListStudentsPaged(ctx context.Context, search, trackID string, limit, offset int) ([]StudentSummary, int, error) {
	limit, offset = ClampPage(limit, offset)
	where := " WHERE u.role = 'STUDENT'"
	args := []any{}
	idx := 1
	if search != "" {
		where += fmt.Sprintf(" AND (LOWER(sp.full_name) LIKE $%d OR LOWER(u.email) LIKE $%d OR LOWER(sp.college) LIKE $%d)", idx, idx, idx)
		args = append(args, "%"+strings.ToLower(search)+"%")
		idx++
	}
	if trackID != "" {
		where += fmt.Sprintf(" AND EXISTS (SELECT 1 FROM track_applications ta2 WHERE ta2.student_id = u.id AND ta2.track_id = $%d)", idx)
		args = append(args, trackID)
		idx++
	}

	var total int
	countSQL := `SELECT COUNT(*) FROM users u JOIN student_profiles sp ON sp.user_id = u.id` + where
	if err := s.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT u.id, u.email, u.role, u.account_status, u.email_verified_at, u.created_at, u.updated_at,
		       sp.full_name, sp.phone, sp.college, sp.degree, sp.department, sp.academic_year,
		       sp.graduation_year, sp.country, sp.state, sp.city, COALESCE(sp.profile_image,''), COALESCE(sp.resume_path,''),
		       (SELECT COUNT(*) FROM track_applications ta WHERE ta.student_id = u.id),
		       (SELECT COUNT(*) FROM certificates c WHERE c.student_id = u.id AND c.status = 'VALID')
		FROM users u
		JOIN student_profiles sp ON sp.user_id = u.id
	` + where + fmt.Sprintf(" ORDER BY u.created_at DESC LIMIT $%d OFFSET $%d", idx, idx+1)
	args = append(args, limit, offset)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []StudentSummary{}
	for rows.Next() {
		var item StudentSummary
		err := rows.Scan(
			&item.User.ID, &item.User.Email, &item.User.Role, &item.User.AccountStatus, &item.User.EmailVerifiedAt, &item.User.CreatedAt, &item.User.UpdatedAt,
			&item.Profile.FullName, &item.Profile.Phone, &item.Profile.College, &item.Profile.Degree, &item.Profile.Department, &item.Profile.AcademicYear,
			&item.Profile.GraduationYear, &item.Profile.Country, &item.Profile.State, &item.Profile.City, &item.Profile.ProfileImage, &item.Profile.ResumePath,
			&item.Applications, &item.Certificates,
		)
		if err != nil {
			return nil, 0, err
		}
		item.Profile.UserID = item.User.ID
		list = append(list, item)
	}
	return list, total, rows.Err()
}

func (s *PgStore) GetEvaluatorProfile(ctx context.Context, userID string) (*domain.EvaluatorProfile, error) {
	var p domain.EvaluatorProfile
	err := s.pool.QueryRow(ctx, `
		SELECT user_id, full_name, phone, designation, bio, created_at, updated_at
		FROM evaluator_profiles WHERE user_id = $1
	`, userID).Scan(&p.UserID, &p.FullName, &p.Phone, &p.Designation, &p.Bio, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &p, err
}

func (s *PgStore) ListEvaluators(ctx context.Context) ([]EvaluatorSummary, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.email, u.role, u.account_status, u.email_verified_at, u.created_at, u.updated_at,
		       ep.full_name, ep.phone, ep.designation, ep.bio
		FROM users u
		JOIN evaluator_profiles ep ON ep.user_id = u.id
		WHERE u.role = 'EVALUATOR'
		ORDER BY u.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []EvaluatorSummary{}
	for rows.Next() {
		var e EvaluatorSummary
		if err := rows.Scan(
			&e.User.ID, &e.User.Email, &e.User.Role, &e.User.AccountStatus, &e.User.EmailVerifiedAt, &e.User.CreatedAt, &e.User.UpdatedAt,
			&e.Profile.FullName, &e.Profile.Phone, &e.Profile.Designation, &e.Profile.Bio,
		); err != nil {
			return nil, err
		}
		e.Profile.UserID = e.User.ID
		tRows, err := s.pool.Query(ctx, `SELECT track_id, can_edit_content FROM track_evaluators WHERE evaluator_id = $1 AND revoked_at IS NULL`, e.User.ID)
		if err == nil {
			for tRows.Next() {
				var tid string
				var canEdit bool
				if err := tRows.Scan(&tid, &canEdit); err == nil {
					e.AssignedTracks = append(e.AssignedTracks, tid)
					if canEdit {
						e.CanEditTracks = append(e.CanEditTracks, tid)
					}
				}
			}
			tRows.Close()
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *PgStore) GetAdminProfile(ctx context.Context, userID string) (*domain.AdminProfile, error) {
	var p domain.AdminProfile
	err := s.pool.QueryRow(ctx, `
		SELECT user_id, full_name, designation, created_at, updated_at
		FROM admin_profiles WHERE user_id = $1
	`, userID).Scan(&p.UserID, &p.FullName, &p.Designation, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &p, err
}

func (s *PgStore) CreateSession(ctx context.Context, sess domain.AuthSession) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO auth_sessions (id, user_id, token_hash, created_at, expires_at, last_activity_at, ip_address, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, sess.ID, sess.UserID, sess.TokenHash, sess.CreatedAt, sess.ExpiresAt, sess.LastActivityAt, sess.IPAddress, sess.UserAgent)
	return err
}

func (s *PgStore) GetSessionByTokenHash(ctx context.Context, tokenHash string) (*domain.AuthSession, error) {
	var sess domain.AuthSession
	err := s.pool.QueryRow(ctx, `
		SELECT id, user_id, token_hash, created_at, expires_at, last_activity_at, revoked_at, ip_address, user_agent
		FROM auth_sessions WHERE token_hash = $1
	`, tokenHash).Scan(
		&sess.ID, &sess.UserID, &sess.TokenHash, &sess.CreatedAt, &sess.ExpiresAt,
		&sess.LastActivityAt, &sess.RevokedAt, &sess.IPAddress, &sess.UserAgent,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &sess, err
}

func (s *PgStore) TouchSession(ctx context.Context, sessionID string, at time.Time) error {
	_, err := s.pool.Exec(ctx, `UPDATE auth_sessions SET last_activity_at = $1 WHERE id = $2`, at, sessionID)
	return err
}

func (s *PgStore) RevokeSession(ctx context.Context, sessionID string) error {
	_, err := s.pool.Exec(ctx, `UPDATE auth_sessions SET revoked_at = NOW() WHERE id = $1 AND revoked_at IS NULL`, sessionID)
	return err
}

func (s *PgStore) RevokeAllUserSessions(ctx context.Context, userID string) error {
	_, err := s.pool.Exec(ctx, `UPDATE auth_sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
	return err
}

func (s *PgStore) CreateEmailVerificationToken(ctx context.Context, tok domain.OneTimeToken) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO email_verification_tokens (id, user_id, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, tok.ID, tok.UserID, tok.TokenHash, tok.ExpiresAt, tok.CreatedAt)
	return err
}

func (s *PgStore) ConsumeEmailVerificationToken(ctx context.Context, tokenHash string) (*domain.OneTimeToken, error) {
	var tok domain.OneTimeToken
	err := s.pool.QueryRow(ctx, `
		UPDATE email_verification_tokens
		SET used_at = NOW()
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > NOW()
		RETURNING id, user_id, expires_at, used_at, created_at
	`, tokenHash).Scan(&tok.ID, &tok.UserID, &tok.ExpiresAt, &tok.UsedAt, &tok.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrAlreadyConsumed
	}
	return &tok, err
}

func (s *PgStore) CreatePasswordResetToken(ctx context.Context, tok domain.OneTimeToken) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO password_reset_tokens (id, user_id, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, tok.ID, tok.UserID, tok.TokenHash, tok.ExpiresAt, tok.CreatedAt)
	return err
}

func (s *PgStore) ConsumePasswordResetToken(ctx context.Context, tokenHash string) (*domain.OneTimeToken, error) {
	var tok domain.OneTimeToken
	err := s.pool.QueryRow(ctx, `
		UPDATE password_reset_tokens
		SET used_at = NOW()
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > NOW()
		RETURNING id, user_id, expires_at, used_at, created_at
	`, tokenHash).Scan(&tok.ID, &tok.UserID, &tok.ExpiresAt, &tok.UsedAt, &tok.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrAlreadyConsumed
	}
	return &tok, err
}

func (s *PgStore) GetInvitationByTokenHash(ctx context.Context, tokenHash string) (*domain.OneTimeToken, error) {
	var tok domain.OneTimeToken
	err := s.pool.QueryRow(ctx, `
		SELECT id, user_id, email, role, token_hash, invited_by, expires_at, accepted_at, created_at
		FROM account_invitations
		WHERE token_hash = $1 AND accepted_at IS NULL AND expires_at > NOW()
	`, tokenHash).Scan(&tok.ID, &tok.UserID, &tok.Email, &tok.Role, &tok.TokenHash, &tok.InvitedBy, &tok.ExpiresAt, &tok.UsedAt, &tok.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrAlreadyConsumed
	}
	return &tok, err
}

func (s *PgStore) MarkInvitationAccepted(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE account_invitations SET accepted_at = NOW() WHERE id = $1`, id)
	return err
}

func (s *PgStore) ReplaceAccountInvitation(ctx context.Context, inv domain.OneTimeToken) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `UPDATE account_invitations SET accepted_at = NOW() WHERE user_id = $1 AND accepted_at IS NULL`, inv.UserID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO account_invitations (id, user_id, email, role, token_hash, invited_by, expires_at, created_at)
		VALUES ($1, $2, $3, 'EVALUATOR', $4, $5, $6, $7)
	`, inv.ID, inv.UserID, strings.ToLower(inv.Email), inv.TokenHash, inv.InvitedBy, inv.ExpiresAt, inv.CreatedAt)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *PgStore) ListTracks(ctx context.Context, f TrackFilter) ([]domain.InternshipTrack, error) {
	query := `
		SELECT id, title, slug, domain, short_description, description, banner_path,
		       enrollment_price_paise, currency, duration_label, duration_weeks, start_date,
		       end_date, application_deadline, eligibility, prerequisites, learning_outcomes,
		       available_seats, payment_policy, refund_policy_summary, status, is_featured,
		       COALESCE(created_by::text,''), created_at, updated_at
		FROM internship_tracks WHERE 1=1
	`
	args := []any{}
	idx := 1
	if !f.IncludeAll {
		query += " AND status IN ('PUBLISHED','ENROLLMENT_CLOSED','IN_PROGRESS')"
	}
	if f.Domain != "" {
		query += fmt.Sprintf(" AND LOWER(domain) = LOWER($%d)", idx)
		args = append(args, f.Domain)
		idx++
	}
	if f.MaxPrice != nil {
		query += fmt.Sprintf(" AND enrollment_price_paise <= $%d", idx)
		args = append(args, *f.MaxPrice)
		idx++
	}
	if f.MaxWeeks != nil {
		query += fmt.Sprintf(" AND duration_weeks <= $%d", idx)
		args = append(args, *f.MaxWeeks)
		idx++
	}
	if f.Availability == "open" {
		query += " AND status = 'PUBLISHED' AND application_deadline > NOW()"
	}
	if f.Search != "" {
		query += fmt.Sprintf(" AND (LOWER(title) LIKE $%d OR LOWER(short_description) LIKE $%d OR LOWER(domain) LIKE $%d)", idx, idx, idx)
		args = append(args, "%"+strings.ToLower(f.Search)+"%")
		idx++
	}
	query += " ORDER BY is_featured DESC, start_date ASC"

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tracks := []domain.InternshipTrack{}
	for rows.Next() {
		t, err := scanTrack(rows)
		if err != nil {
			return nil, err
		}
		topics, _ := s.listTrackTopics(ctx, t.ID)
		t.Topics = topics
		tracks = append(tracks, t)
	}
	return tracks, rows.Err()
}

func scanTrack(row pgx.Row) (domain.InternshipTrack, error) {
	var t domain.InternshipTrack
	var outcomesRaw []byte
	err := row.Scan(
		&t.ID, &t.Title, &t.Slug, &t.Domain, &t.ShortDescription, &t.Description, &t.BannerPath,
		&t.EnrollmentPricePaise, &t.Currency, &t.DurationLabel, &t.DurationWeeks, &t.StartDate,
		&t.EndDate, &t.ApplicationDeadline, &t.Eligibility, &t.Prerequisites, &outcomesRaw,
		&t.AvailableSeats, &t.PaymentPolicy, &t.RefundPolicySummary, &t.Status, &t.IsFeatured,
		&t.CreatedBy, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return t, err
	}
	_ = json.Unmarshal(outcomesRaw, &t.LearningOutcomes)
	return t, nil
}

func (s *PgStore) listTrackTopics(ctx context.Context, trackID string) ([]domain.TrackTopic, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, track_id, title, description, display_order, created_at FROM track_topics WHERE track_id = $1 ORDER BY display_order ASC`, trackID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.TrackTopic{}
	for rows.Next() {
		var tp domain.TrackTopic
		if err := rows.Scan(&tp.ID, &tp.TrackID, &tp.Title, &tp.Description, &tp.DisplayOrder, &tp.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, tp)
	}
	return out, rows.Err()
}

func (s *PgStore) GetTrackBySlug(ctx context.Context, slug string) (*domain.InternshipTrack, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, title, slug, domain, short_description, description, banner_path,
		       enrollment_price_paise, currency, duration_label, duration_weeks, start_date,
		       end_date, application_deadline, eligibility, prerequisites, learning_outcomes,
		       available_seats, payment_policy, refund_policy_summary, status, is_featured,
		       COALESCE(created_by::text,''), created_at, updated_at
		FROM internship_tracks WHERE slug = $1
	`, slug)
	t, err := scanTrack(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	t.Topics, _ = s.listTrackTopics(ctx, t.ID)
	return &t, nil
}

func (s *PgStore) GetTrackByID(ctx context.Context, id string) (*domain.InternshipTrack, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, title, slug, domain, short_description, description, banner_path,
		       enrollment_price_paise, currency, duration_label, duration_weeks, start_date,
		       end_date, application_deadline, eligibility, prerequisites, learning_outcomes,
		       available_seats, payment_policy, refund_policy_summary, status, is_featured,
		       COALESCE(created_by::text,''), created_at, updated_at
		FROM internship_tracks WHERE id = $1
	`, id)
	t, err := scanTrack(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	t.Topics, _ = s.listTrackTopics(ctx, t.ID)
	return &t, nil
}

func (s *PgStore) CreateTrack(ctx context.Context, t domain.InternshipTrack, topics []domain.TrackTopic) (*domain.InternshipTrack, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if t.LearningOutcomes == nil {
		t.LearningOutcomes = []string{}
	}
	outcomesJSON, _ := json.Marshal(t.LearningOutcomes)
	var createdBy any
	if t.CreatedBy != "" {
		createdBy = t.CreatedBy
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO internship_tracks (
			id, title, slug, domain, short_description, description, banner_path,
			enrollment_price_paise, currency, duration_label, duration_weeks, start_date,
			end_date, application_deadline, eligibility, prerequisites, learning_outcomes,
			available_seats, payment_policy, refund_policy_summary, status, is_featured, created_by, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25)
	`, t.ID, t.Title, t.Slug, t.Domain, t.ShortDescription, t.Description, t.BannerPath,
		t.EnrollmentPricePaise, t.Currency, t.DurationLabel, t.DurationWeeks, t.StartDate,
		t.EndDate, t.ApplicationDeadline, t.Eligibility, t.Prerequisites, outcomesJSON,
		t.AvailableSeats, t.PaymentPolicy, t.RefundPolicySummary, t.Status, t.IsFeatured, createdBy, t.CreatedAt, t.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}

	for _, tp := range topics {
		_, err = tx.Exec(ctx, `
			INSERT INTO track_topics (id, track_id, title, description, display_order, created_at)
			VALUES ($1, $2, $3, $4, $5, NOW())
		`, uuid.NewString(), t.ID, tp.Title, tp.Description, tp.DisplayOrder)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetTrackByID(ctx, t.ID)
}

func (s *PgStore) UpdateTrack(ctx context.Context, t domain.InternshipTrack, topics []domain.TrackTopic) (*domain.InternshipTrack, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if t.LearningOutcomes == nil {
		t.LearningOutcomes = []string{}
	}
	outcomesJSON, _ := json.Marshal(t.LearningOutcomes)
	ct, err := tx.Exec(ctx, `
		UPDATE internship_tracks SET
			title=$2, slug=$3, domain=$4, short_description=$5, description=$6, banner_path=$7,
			enrollment_price_paise=$8, currency=$9, duration_label=$10, duration_weeks=$11,
			start_date=$12, end_date=$13, application_deadline=$14, eligibility=$15, prerequisites=$16,
			learning_outcomes=$17, available_seats=$18, payment_policy=$19, refund_policy_summary=$20,
			status=$21, is_featured=$22, updated_at=NOW()
		WHERE id=$1
	`, t.ID, t.Title, t.Slug, t.Domain, t.ShortDescription, t.Description, t.BannerPath,
		t.EnrollmentPricePaise, t.Currency, t.DurationLabel, t.DurationWeeks,
		t.StartDate, t.EndDate, t.ApplicationDeadline, t.Eligibility, t.Prerequisites,
		outcomesJSON, t.AvailableSeats, t.PaymentPolicy, t.RefundPolicySummary, t.Status, t.IsFeatured)
	if err != nil {
		return nil, err
	}
	if ct.RowsAffected() == 0 {
		return nil, ErrNotFound
	}

	if topics != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM track_topics WHERE track_id = $1`, t.ID); err != nil {
			return nil, err
		}
		for _, tp := range topics {
			if _, err := tx.Exec(ctx, `
				INSERT INTO track_topics (id, track_id, title, description, display_order, created_at)
				VALUES ($1, $2, $3, $4, $5, NOW())
			`, uuid.NewString(), t.ID, tp.Title, tp.Description, tp.DisplayOrder); err != nil {
				return nil, err
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetTrackByID(ctx, t.ID)
}

func (s *PgStore) AssignTrackEvaluator(ctx context.Context, te domain.TrackEvaluator) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO track_evaluators (id, track_id, evaluator_id, can_edit_content, assigned_by, assigned_at, revoked_at)
		VALUES ($1, $2, $3, $4, $5, $6, NULL)
		ON CONFLICT (track_id, evaluator_id) DO UPDATE
		SET can_edit_content = EXCLUDED.can_edit_content, assigned_by = EXCLUDED.assigned_by, assigned_at = EXCLUDED.assigned_at, revoked_at = NULL
	`, te.ID, te.TrackID, te.EvaluatorID, te.CanEditContent, te.AssignedBy, te.AssignedAt)
	return err
}

func (s *PgStore) RevokeTrackEvaluator(ctx context.Context, trackID, evaluatorID string) error {
	_, err := s.pool.Exec(ctx, `UPDATE track_evaluators SET revoked_at = NOW() WHERE track_id = $1 AND evaluator_id = $2`, trackID, evaluatorID)
	return err
}

func (s *PgStore) GetEvaluatorTrackPermission(ctx context.Context, evaluatorID, trackID string) (bool, bool, error) {
	var canEdit bool
	err := s.pool.QueryRow(ctx, `
		SELECT can_edit_content FROM track_evaluators
		WHERE evaluator_id = $1 AND track_id = $2 AND revoked_at IS NULL
	`, evaluatorID, trackID).Scan(&canEdit)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return true, canEdit, nil
}

func (s *PgStore) ListEvaluatorTracks(ctx context.Context, evaluatorID string) ([]EvaluatorTrackView, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT te.track_id, te.can_edit_content
		FROM track_evaluators te
		WHERE te.evaluator_id = $1 AND te.revoked_at IS NULL
	`, evaluatorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var views []EvaluatorTrackView
	for rows.Next() {
		var tid string
		var canEdit bool
		if err := rows.Scan(&tid, &canEdit); err != nil {
			return nil, err
		}
		tr, err := s.GetTrackByID(ctx, tid)
		if err != nil {
			continue
		}
		var studentCount, pending int
		_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM track_applications WHERE track_id = $1 AND status = 'ACCEPTED'`, tid).Scan(&studentCount)
		_ = s.pool.QueryRow(ctx, `
			SELECT COUNT(*) FROM assignment_submissions s
			JOIN assignments a ON a.id = s.assignment_id
			WHERE a.track_id = $1 AND s.is_latest = TRUE AND s.status IN ('SUBMITTED','RESUBMITTED','UNDER_EVALUATION')
		`, tid).Scan(&pending)
		views = append(views, EvaluatorTrackView{
			Track:          *tr,
			CanEditContent: canEdit,
			StudentCount:   studentCount,
			PendingEvals:   pending,
		})
	}
	return views, rows.Err()
}
