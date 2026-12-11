package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/tylosolution/platform/internal/domain"
	"strings"
)

func (s *PgStore) CreateApplication(ctx context.Context, app domain.TrackApplication) (*domain.TrackApplication, error) {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO track_applications (
			id, track_id, student_id, status, eligibility_confirmed, statement_of_purpose,
			payment_exempt, exemption_reason, submitted_at, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
	`, app.ID, app.TrackID, app.StudentID, app.Status, app.EligibilityConfirmed, app.StatementOfPurpose,
		app.PaymentExempt, app.ExemptionReason, app.SubmittedAt, app.CreatedAt, app.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrDuplicateApp
		}
		return nil, err
	}
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO application_status_history (id, application_id, from_status, to_status, changed_by, reason, created_at)
		VALUES ($1,$2,'NONE',$3,$4,'Application submitted',NOW())
	`, uuid.NewString(), app.ID, app.Status, app.StudentID)
	return s.GetApplicationByID(ctx, app.ID)
}

func (s *PgStore) GetApplicationByID(ctx context.Context, id string) (*domain.TrackApplication, error) {
	var a domain.TrackApplication
	err := s.pool.QueryRow(ctx, `
		SELECT ta.id, ta.track_id, ta.student_id, ta.status, ta.eligibility_confirmed, ta.statement_of_purpose,
		       ta.payment_exempt, ta.exemption_reason, ta.admin_notes, ta.allow_reapply,
		       COALESCE(ta.reviewed_by::text,''), ta.reviewed_at, ta.submitted_at, ta.created_at, ta.updated_at,
		       it.title, sp.full_name, u.email
		FROM track_applications ta
		JOIN internship_tracks it ON it.id = ta.track_id
		JOIN users u ON u.id = ta.student_id
		LEFT JOIN student_profiles sp ON sp.user_id = ta.student_id
		WHERE ta.id = $1
	`, id).Scan(
		&a.ID, &a.TrackID, &a.StudentID, &a.Status, &a.EligibilityConfirmed, &a.StatementOfPurpose,
		&a.PaymentExempt, &a.ExemptionReason, &a.AdminNotes, &a.AllowReapply,
		&a.ReviewedBy, &a.ReviewedAt, &a.SubmittedAt, &a.CreatedAt, &a.UpdatedAt,
		&a.TrackTitle, &a.StudentName, &a.StudentEmail,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &a, err
}

func (s *PgStore) GetStudentTrackApplication(ctx context.Context, studentID, trackID string) (*domain.TrackApplication, error) {
	var id string
	err := s.pool.QueryRow(ctx, `
		SELECT id FROM track_applications
		WHERE student_id = $1 AND track_id = $2 AND status NOT IN ('WITHDRAWN','CANCELLED')
		ORDER BY created_at DESC LIMIT 1
	`, studentID, trackID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.GetApplicationByID(ctx, id)
}

func (s *PgStore) ListStudentApplications(ctx context.Context, studentID string) ([]domain.TrackApplication, error) {
	return s.listApplicationsQuery(ctx, " WHERE ta.student_id = $1", studentID)
}

func (s *PgStore) ListApplications(ctx context.Context, trackID, status string) ([]domain.TrackApplication, error) {
	where := " WHERE 1=1"
	var args []any
	idx := 1
	if trackID != "" {
		where += fmt.Sprintf(" AND ta.track_id = $%d", idx)
		args = append(args, trackID)
		idx++
	}
	if status != "" {
		where += fmt.Sprintf(" AND ta.status = $%d", idx)
		args = append(args, status)
		idx++
	}
	return s.listApplicationsQuery(ctx, where, args...)
}

func (s *PgStore) listApplicationsQuery(ctx context.Context, where string, args ...any) ([]domain.TrackApplication, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT ta.id, ta.track_id, ta.student_id, ta.status, ta.eligibility_confirmed, ta.statement_of_purpose,
		       ta.payment_exempt, ta.exemption_reason, ta.admin_notes, ta.allow_reapply,
		       COALESCE(ta.reviewed_by::text,''), ta.reviewed_at, ta.submitted_at, ta.created_at, ta.updated_at,
		       it.title, COALESCE(sp.full_name,''), u.email
		FROM track_applications ta
		JOIN internship_tracks it ON it.id = ta.track_id
		JOIN users u ON u.id = ta.student_id
		LEFT JOIN student_profiles sp ON sp.user_id = ta.student_id
	`+where+" ORDER BY ta.created_at DESC LIMIT 300", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []domain.TrackApplication{}
	for rows.Next() {
		var a domain.TrackApplication
		if err := rows.Scan(
			&a.ID, &a.TrackID, &a.StudentID, &a.Status, &a.EligibilityConfirmed, &a.StatementOfPurpose,
			&a.PaymentExempt, &a.ExemptionReason, &a.AdminNotes, &a.AllowReapply,
			&a.ReviewedBy, &a.ReviewedAt, &a.SubmittedAt, &a.CreatedAt, &a.UpdatedAt,
			&a.TrackTitle, &a.StudentName, &a.StudentEmail,
		); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (s *PgStore) UpdateApplicationStatus(ctx context.Context, appID string, toStatus domain.ApplicationStatus, changedBy, reason, adminNotes string, paymentExempt *bool, exemptionReason string) (*domain.TrackApplication, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var fromStatus string
	err = tx.QueryRow(ctx, `SELECT status FROM track_applications WHERE id = $1`, appID).Scan(&fromStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	var actor any
	if changedBy != "" {
		actor = changedBy
	}
	_, err = tx.Exec(ctx, `
		UPDATE track_applications
		SET status = $2::varchar,
		    admin_notes = CASE WHEN $3 <> '' THEN $3 ELSE admin_notes END,
		    payment_exempt = COALESCE($4::boolean, payment_exempt),
		    exemption_reason = CASE WHEN $5 <> '' THEN $5 ELSE exemption_reason END,
		    reviewed_by = CASE WHEN $2::varchar IN ('ACCEPTED','REJECTED','WAITLISTED') AND $6::uuid IS NOT NULL THEN $6::uuid ELSE reviewed_by END,
		    reviewed_at = CASE WHEN $2::varchar IN ('ACCEPTED','REJECTED','WAITLISTED') THEN NOW() ELSE reviewed_at END,
		    updated_at = NOW()
		WHERE id = $1
	`, appID, string(toStatus), adminNotes, paymentExempt, exemptionReason, actor)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO application_status_history (id, application_id, from_status, to_status, changed_by, reason, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
	`, uuid.NewString(), appID, fromStatus, toStatus, actor, reason)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetApplicationByID(ctx, appID)
}

func (s *PgStore) CreateOfferLetter(ctx context.Context, ol domain.OfferLetter) (*domain.OfferLetter, error) {
	var issuedBy any
	if ol.IssuedBy != "" {
		issuedBy = ol.IssuedBy
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO offer_letters (id, application_id, student_id, track_id, offer_reference, version, storage_key, issued_by, issued_at, terms_snapshot)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	`, ol.ID, ol.ApplicationID, ol.StudentID, ol.TrackID, ol.OfferReference, ol.Version, ol.StorageKey, issuedBy, ol.IssuedAt, ol.TermsSnapshot)
	if err != nil {
		return nil, err
	}
	return &ol, nil
}

func (s *PgStore) GetOfferLetterByApplication(ctx context.Context, appID string) (*domain.OfferLetter, error) {
	var ol domain.OfferLetter
	err := s.pool.QueryRow(ctx, `
		SELECT id, application_id, student_id, track_id, offer_reference, version, storage_key, COALESCE(issued_by::text,''), issued_at, terms_snapshot
		FROM offer_letters WHERE application_id = $1 ORDER BY version DESC LIMIT 1
	`, appID).Scan(&ol.ID, &ol.ApplicationID, &ol.StudentID, &ol.TrackID, &ol.OfferReference, &ol.Version, &ol.StorageKey, &ol.IssuedBy, &ol.IssuedAt, &ol.TermsSnapshot)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &ol, err
}

func (s *PgStore) ListModulesByTrack(ctx context.Context, trackID string, includeArchived bool) ([]domain.CourseModule, error) {
	q := `
		SELECT id, track_id, title, description, content_html, learning_objectives, estimated_minutes,
		       display_order, is_required, prerequisite_module_id::text, version, is_archived,
		       COALESCE(created_by::text,''), created_at, updated_at
		FROM course_modules WHERE track_id = $1
	`
	if !includeArchived {
		q += " AND is_archived = FALSE"
	}
	q += " ORDER BY display_order ASC, created_at ASC"

	rows, err := s.pool.Query(ctx, q, trackID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []domain.CourseModule{}
	for rows.Next() {
		var m domain.CourseModule
		var objRaw []byte
		if err := rows.Scan(
			&m.ID, &m.TrackID, &m.Title, &m.Description, &m.ContentHTML, &objRaw, &m.EstimatedMinutes,
			&m.DisplayOrder, &m.IsRequired, &m.PrerequisiteModuleID, &m.Version, &m.IsArchived,
			&m.CreatedBy, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(objRaw, &m.LearningObjectives)
		m.Resources, _ = s.listModuleResources(ctx, m.ID)
		list = append(list, m)
	}
	return list, rows.Err()
}

func (s *PgStore) listModuleResources(ctx context.Context, moduleID string) ([]domain.ModuleResource, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, module_id, title, resource_type, storage_key, external_url, file_size_bytes, mime_type, display_order, created_at
		FROM module_resources WHERE module_id = $1 ORDER BY display_order ASC
	`, moduleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := []domain.ModuleResource{}
	for rows.Next() {
		var r domain.ModuleResource
		if err := rows.Scan(&r.ID, &r.ModuleID, &r.Title, &r.ResourceType, &r.StorageKey, &r.ExternalURL, &r.FileSizeBytes, &r.MimeType, &r.DisplayOrder, &r.CreatedAt); err != nil {
			return nil, err
		}
		res = append(res, r)
	}
	return res, rows.Err()
}

func (s *PgStore) GetModuleByID(ctx context.Context, moduleID string) (*domain.CourseModule, error) {
	var m domain.CourseModule
	var objRaw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT id, track_id, title, description, content_html, learning_objectives, estimated_minutes,
		       display_order, is_required, prerequisite_module_id::text, version, is_archived,
		       COALESCE(created_by::text,''), created_at, updated_at
		FROM course_modules WHERE id = $1
	`, moduleID).Scan(
		&m.ID, &m.TrackID, &m.Title, &m.Description, &m.ContentHTML, &objRaw, &m.EstimatedMinutes,
		&m.DisplayOrder, &m.IsRequired, &m.PrerequisiteModuleID, &m.Version, &m.IsArchived,
		&m.CreatedBy, &m.CreatedAt, &m.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(objRaw, &m.LearningObjectives)
	m.Resources, _ = s.listModuleResources(ctx, m.ID)
	return &m, nil
}

func (s *PgStore) CreateModule(ctx context.Context, m domain.CourseModule, resources []domain.ModuleResource) (*domain.CourseModule, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if m.LearningObjectives == nil {
		m.LearningObjectives = []string{}
	}
	objJSON, _ := json.Marshal(m.LearningObjectives)
	var createdBy any
	if m.CreatedBy != "" {
		createdBy = m.CreatedBy
	}
	var prereq any
	if m.PrerequisiteModuleID != nil && strings.TrimSpace(*m.PrerequisiteModuleID) != "" {
		prereq = strings.TrimSpace(*m.PrerequisiteModuleID)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO course_modules (id, track_id, title, description, content_html, learning_objectives, estimated_minutes, display_order, is_required, prerequisite_module_id, version, is_archived, created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,1,FALSE,$11,$12,$13)
	`, m.ID, m.TrackID, m.Title, m.Description, m.ContentHTML, objJSON, m.EstimatedMinutes, m.DisplayOrder, m.IsRequired, prereq, createdBy, m.CreatedAt, m.UpdatedAt)
	if err != nil {
		return nil, err
	}
	for _, r := range resources {
		_, err = tx.Exec(ctx, `
			INSERT INTO module_resources (id, module_id, title, resource_type, storage_key, external_url, file_size_bytes, mime_type, display_order, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW())
		`, uuid.NewString(), m.ID, r.Title, r.ResourceType, r.StorageKey, r.ExternalURL, r.FileSizeBytes, r.MimeType, r.DisplayOrder)
		if err != nil {
			return nil, err
		}
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO module_content_versions (id, module_id, version, title, description, content_html, changed_by, change_summary, created_at)
		VALUES ($1,$2,1,$3,$4,$5,$6,'Initial module creation',NOW())
	`, uuid.NewString(), m.ID, m.Title, m.Description, m.ContentHTML, createdBy)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetModuleByID(ctx, m.ID)
}

func (s *PgStore) UpdateModule(ctx context.Context, m domain.CourseModule, resources []domain.ModuleResource, changedBy, summary string) (*domain.CourseModule, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if m.LearningObjectives == nil {
		m.LearningObjectives = []string{}
	}
	objJSON, _ := json.Marshal(m.LearningObjectives)
	var prereq any
	if m.PrerequisiteModuleID != nil && strings.TrimSpace(*m.PrerequisiteModuleID) != "" {
		prereq = strings.TrimSpace(*m.PrerequisiteModuleID)
	}
	var newVer int
	err = tx.QueryRow(ctx, `
		UPDATE course_modules SET
			title=$2, description=$3, content_html=$4, learning_objectives=$5, estimated_minutes=$6,
			display_order=$7, is_required=$8, prerequisite_module_id=$9, is_archived=$10,
			version = version + 1, updated_at = NOW()
		WHERE id = $1
		RETURNING version
	`, m.ID, m.Title, m.Description, m.ContentHTML, objJSON, m.EstimatedMinutes, m.DisplayOrder, m.IsRequired, prereq, m.IsArchived).Scan(&newVer)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if resources != nil {
		_, _ = tx.Exec(ctx, `DELETE FROM module_resources WHERE module_id = $1`, m.ID)
		for _, r := range resources {
			_, _ = tx.Exec(ctx, `
				INSERT INTO module_resources (id, module_id, title, resource_type, storage_key, external_url, file_size_bytes, mime_type, display_order, created_at)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW())
			`, uuid.NewString(), m.ID, r.Title, r.ResourceType, r.StorageKey, r.ExternalURL, r.FileSizeBytes, r.MimeType, r.DisplayOrder)
		}
	}
	var actor any
	if changedBy != "" {
		actor = changedBy
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO module_content_versions (id, module_id, version, title, description, content_html, changed_by, change_summary, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW())
	`, uuid.NewString(), m.ID, newVer, m.Title, m.Description, m.ContentHTML, actor, summary)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetModuleByID(ctx, m.ID)
}

func (s *PgStore) RecordModuleAccess(ctx context.Context, studentID, moduleID string) (*domain.ModuleProgress, error) {
	var mp domain.ModuleProgress
	err := s.pool.QueryRow(ctx, `
		INSERT INTO module_progress (id, module_id, student_id, status, first_accessed_at, last_accessed_at, access_count)
		VALUES ($1, $2, $3, 'IN_PROGRESS', NOW(), NOW(), 1)
		ON CONFLICT (module_id, student_id) DO UPDATE
		SET status = CASE WHEN module_progress.status = 'COMPLETED' THEN 'COMPLETED' ELSE 'IN_PROGRESS' END,
		    first_accessed_at = COALESCE(module_progress.first_accessed_at, NOW()),
		    last_accessed_at = NOW(),
		    access_count = module_progress.access_count + 1
		RETURNING id, module_id, student_id, status, first_accessed_at, last_accessed_at, access_count, completed_at, completed_module_version
	`, uuid.NewString(), moduleID, studentID).Scan(
		&mp.ID, &mp.ModuleID, &mp.StudentID, &mp.Status, &mp.FirstAccessedAt, &mp.LastAccessedAt, &mp.AccessCount, &mp.CompletedAt, &mp.CompletedModuleVersion,
	)
	return &mp, err
}

func (s *PgStore) MarkModuleCompleted(ctx context.Context, studentID, moduleID string, version int) (*domain.ModuleProgress, error) {
	var mp domain.ModuleProgress
	err := s.pool.QueryRow(ctx, `
		INSERT INTO module_progress (id, module_id, student_id, status, first_accessed_at, last_accessed_at, access_count, completed_at, completed_module_version)
		VALUES ($1, $2, $3, 'COMPLETED', NOW(), NOW(), 1, NOW(), $4)
		ON CONFLICT (module_id, student_id) DO UPDATE
		SET status = 'COMPLETED',
		    completed_at = COALESCE(module_progress.completed_at, NOW()),
		    completed_module_version = COALESCE(module_progress.completed_module_version, $4),
		    last_accessed_at = NOW()
		RETURNING id, module_id, student_id, status, first_accessed_at, last_accessed_at, access_count, completed_at, completed_module_version
	`, uuid.NewString(), moduleID, studentID, version).Scan(
		&mp.ID, &mp.ModuleID, &mp.StudentID, &mp.Status, &mp.FirstAccessedAt, &mp.LastAccessedAt, &mp.AccessCount, &mp.CompletedAt, &mp.CompletedModuleVersion,
	)
	return &mp, err
}

func (s *PgStore) ListModuleProgress(ctx context.Context, studentID, trackID string) ([]domain.ModuleProgress, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT mp.id, mp.module_id, mp.student_id, mp.status, mp.first_accessed_at, mp.last_accessed_at,
		       mp.access_count, mp.completed_at, mp.completed_module_version
		FROM module_progress mp
		JOIN course_modules cm ON cm.id = mp.module_id
		WHERE mp.student_id = $1 AND cm.track_id = $2
	`, studentID, trackID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []domain.ModuleProgress{}
	for rows.Next() {
		var mp domain.ModuleProgress
		if err := rows.Scan(&mp.ID, &mp.ModuleID, &mp.StudentID, &mp.Status, &mp.FirstAccessedAt, &mp.LastAccessedAt, &mp.AccessCount, &mp.CompletedAt, &mp.CompletedModuleVersion); err != nil {
			return nil, err
		}
		list = append(list, mp)
	}
	return list, rows.Err()
}

func (s *PgStore) ListAssignmentsByTrack(ctx context.Context, trackID string, includeInactive bool) ([]domain.Assignment, error) {
	q := `
		SELECT id, track_id, assignment_number, title, description, instructions, max_marks, passing_marks,
		       deadline, submission_format, allowed_file_types, max_file_size_bytes, reference_material_key,
		       allow_resubmission, is_mandatory, is_active, COALESCE(created_by::text,''), created_at, updated_at
		FROM assignments WHERE track_id = $1
	`
	if !includeInactive {
		q += " AND is_active = TRUE"
	}
	q += " ORDER BY assignment_number ASC"
	rows, err := s.pool.Query(ctx, q, trackID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []domain.Assignment{}
	for rows.Next() {
		var a domain.Assignment
		var ftRaw []byte
		if err := rows.Scan(
			&a.ID, &a.TrackID, &a.AssignmentNumber, &a.Title, &a.Description, &a.Instructions,
			&a.MaxMarks, &a.PassingMarks, &a.Deadline, &a.SubmissionFormat, &ftRaw,
			&a.MaxFileSizeBytes, &a.ReferenceMaterialKey, &a.AllowResubmission, &a.IsMandatory,
			&a.IsActive, &a.CreatedBy, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(ftRaw, &a.AllowedFileTypes)
		a.Rubrics, _ = s.listAssignmentRubrics(ctx, a.ID)
		list = append(list, a)
	}
	return list, rows.Err()
}

func (s *PgStore) listAssignmentRubrics(ctx context.Context, assignmentID string) ([]domain.AssignmentRubric, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, assignment_id, criterion, description, max_marks, is_mandatory, display_order FROM assignment_rubrics WHERE assignment_id = $1 ORDER BY display_order ASC`, assignmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.AssignmentRubric
	for rows.Next() {
		var r domain.AssignmentRubric
		if err := rows.Scan(&r.ID, &r.AssignmentID, &r.Criterion, &r.Description, &r.MaxMarks, &r.IsMandatory, &r.DisplayOrder); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *PgStore) GetAssignmentByID(ctx context.Context, id string) (*domain.Assignment, error) {
	var a domain.Assignment
	var ftRaw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT id, track_id, assignment_number, title, description, instructions, max_marks, passing_marks,
		       deadline, submission_format, allowed_file_types, max_file_size_bytes, reference_material_key,
		       allow_resubmission, is_mandatory, is_active, COALESCE(created_by::text,''), created_at, updated_at
		FROM assignments WHERE id = $1
	`, id).Scan(
		&a.ID, &a.TrackID, &a.AssignmentNumber, &a.Title, &a.Description, &a.Instructions,
		&a.MaxMarks, &a.PassingMarks, &a.Deadline, &a.SubmissionFormat, &ftRaw,
		&a.MaxFileSizeBytes, &a.ReferenceMaterialKey, &a.AllowResubmission, &a.IsMandatory,
		&a.IsActive, &a.CreatedBy, &a.CreatedAt, &a.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(ftRaw, &a.AllowedFileTypes)
	a.Rubrics, _ = s.listAssignmentRubrics(ctx, a.ID)
	return &a, nil
}

func (s *PgStore) CreateAssignment(ctx context.Context, a domain.Assignment, rubrics []domain.AssignmentRubric) (*domain.Assignment, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	ftJSON, _ := json.Marshal(a.AllowedFileTypes)
	var createdBy any
	if a.CreatedBy != "" {
		createdBy = a.CreatedBy
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO assignments (
			id, track_id, assignment_number, title, description, instructions, max_marks, passing_marks,
			deadline, submission_format, allowed_file_types, max_file_size_bytes, reference_material_key,
			allow_resubmission, is_mandatory, is_active, created_by, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
	`, a.ID, a.TrackID, a.AssignmentNumber, a.Title, a.Description, a.Instructions, a.MaxMarks, a.PassingMarks,
		a.Deadline, a.SubmissionFormat, ftJSON, a.MaxFileSizeBytes, a.ReferenceMaterialKey,
		a.AllowResubmission, a.IsMandatory, a.IsActive, createdBy, a.CreatedAt, a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	for _, r := range rubrics {
		_, err = tx.Exec(ctx, `
			INSERT INTO assignment_rubrics (id, assignment_id, criterion, description, max_marks, is_mandatory, display_order)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
		`, uuid.NewString(), a.ID, r.Criterion, r.Description, r.MaxMarks, r.IsMandatory, r.DisplayOrder)
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetAssignmentByID(ctx, a.ID)
}

func (s *PgStore) UpdateAssignment(ctx context.Context, a domain.Assignment) (*domain.Assignment, error) {
	ftJSON, _ := json.Marshal(a.AllowedFileTypes)
	ct, err := s.pool.Exec(ctx, `
		UPDATE assignments SET
			title=$2, description=$3, instructions=$4, max_marks=$5, passing_marks=$6, deadline=$7,
			submission_format=$8, allowed_file_types=$9, max_file_size_bytes=$10, allow_resubmission=$11,
			is_mandatory=$12, is_active=$13, updated_at=NOW()
		WHERE id=$1
	`, a.ID, a.Title, a.Description, a.Instructions, a.MaxMarks, a.PassingMarks, a.Deadline,
		a.SubmissionFormat, ftJSON, a.MaxFileSizeBytes, a.AllowResubmission, a.IsMandatory, a.IsActive)
	if err != nil {
		return nil, err
	}
	if ct.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.GetAssignmentByID(ctx, a.ID)
}

func (s *PgStore) CreateSubmission(ctx context.Context, sub domain.AssignmentSubmission, files []domain.SubmissionFile) (*domain.AssignmentSubmission, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var maxVer int
	_ = tx.QueryRow(ctx, `SELECT COALESCE(MAX(version), 0) FROM assignment_submissions WHERE assignment_id=$1 AND student_id=$2`, sub.AssignmentID, sub.StudentID).Scan(&maxVer)
	sub.Version = maxVer + 1
	if sub.Version > 1 {
		sub.Status = domain.SubResubmitted
	}
	_, _ = tx.Exec(ctx, `UPDATE assignment_submissions SET is_latest = FALSE WHERE assignment_id=$1 AND student_id=$2`, sub.AssignmentID, sub.StudentID)

	_, err = tx.Exec(ctx, `
		INSERT INTO assignment_submissions (id, assignment_id, student_id, version, description, submission_url, status, is_latest, submitted_at, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,TRUE,$8,$9)
	`, sub.ID, sub.AssignmentID, sub.StudentID, sub.Version, sub.Description, sub.SubmissionURL, sub.Status, sub.SubmittedAt, sub.CreatedAt)
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		_, err = tx.Exec(ctx, `
			INSERT INTO submission_files (id, submission_id, original_filename, storage_key, mime_type, file_size_bytes, sha256_checksum, uploaded_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,NOW())
		`, uuid.NewString(), sub.ID, f.OriginalFilename, f.StorageKey, f.MimeType, f.FileSizeBytes, f.SHA256Checksum)
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetSubmissionByID(ctx, sub.ID)
}

func (s *PgStore) GetSubmissionByID(ctx context.Context, id string) (*domain.AssignmentSubmission, error) {
	var sub domain.AssignmentSubmission
	err := s.pool.QueryRow(ctx, `
		SELECT s.id, s.assignment_id, s.student_id, s.version, s.description, s.submission_url, s.status, s.is_latest, s.submitted_at, s.created_at,
		       COALESCE(sp.full_name,''), a.track_id, a.title
		FROM assignment_submissions s
		JOIN assignments a ON a.id = s.assignment_id
		LEFT JOIN student_profiles sp ON sp.user_id = s.student_id
		WHERE s.id = $1
	`, id).Scan(&sub.ID, &sub.AssignmentID, &sub.StudentID, &sub.Version, &sub.Description, &sub.SubmissionURL, &sub.Status, &sub.IsLatest, &sub.SubmittedAt, &sub.CreatedAt, &sub.StudentName, &sub.TrackID, &sub.AssignmentTitle)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	sub.Files, _ = s.listSubmissionFiles(ctx, sub.ID)
	return &sub, nil
}

func (s *PgStore) listSubmissionFiles(ctx context.Context, subID string) ([]domain.SubmissionFile, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, submission_id, original_filename, storage_key, mime_type, file_size_bytes, sha256_checksum, uploaded_at FROM submission_files WHERE submission_id = $1`, subID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.SubmissionFile{}
	for rows.Next() {
		var f domain.SubmissionFile
		if err := rows.Scan(&f.ID, &f.SubmissionID, &f.OriginalFilename, &f.StorageKey, &f.MimeType, &f.FileSizeBytes, &f.SHA256Checksum, &f.UploadedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *PgStore) ListStudentSubmissions(ctx context.Context, studentID, assignmentID string) ([]domain.AssignmentSubmission, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT s.id, s.assignment_id, s.student_id, s.version, s.description, s.submission_url, s.status, s.is_latest, s.submitted_at, s.created_at,
		       COALESCE(sp.full_name,''), a.track_id, a.title
		FROM assignment_submissions s
		JOIN assignments a ON a.id = s.assignment_id
		LEFT JOIN student_profiles sp ON sp.user_id = s.student_id
		WHERE s.student_id = $1 AND ($2 = '' OR s.assignment_id::text = $2)
		ORDER BY s.version DESC
	`, studentID, assignmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.AssignmentSubmission{}
	for rows.Next() {
		var sub domain.AssignmentSubmission
		if err := rows.Scan(&sub.ID, &sub.AssignmentID, &sub.StudentID, &sub.Version, &sub.Description, &sub.SubmissionURL, &sub.Status, &sub.IsLatest, &sub.SubmittedAt, &sub.CreatedAt, &sub.StudentName, &sub.TrackID, &sub.AssignmentTitle); err != nil {
			return nil, err
		}
		sub.Files, _ = s.listSubmissionFiles(ctx, sub.ID)
		out = append(out, sub)
	}
	return out, rows.Err()
}

func (s *PgStore) ListTrackSubmissions(ctx context.Context, trackID string) ([]domain.AssignmentSubmission, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT s.id, s.assignment_id, s.student_id, s.version, s.description, s.submission_url, s.status, s.is_latest, s.submitted_at, s.created_at,
		       COALESCE(sp.full_name,''), a.track_id, a.title
		FROM assignment_submissions s
		JOIN assignments a ON a.id = s.assignment_id
		LEFT JOIN student_profiles sp ON sp.user_id = s.student_id
		WHERE a.track_id = $1 AND s.is_latest = TRUE
		ORDER BY s.submitted_at DESC
	`, trackID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.AssignmentSubmission{}
	for rows.Next() {
		var sub domain.AssignmentSubmission
		if err := rows.Scan(&sub.ID, &sub.AssignmentID, &sub.StudentID, &sub.Version, &sub.Description, &sub.SubmissionURL, &sub.Status, &sub.IsLatest, &sub.SubmittedAt, &sub.CreatedAt, &sub.StudentName, &sub.TrackID, &sub.AssignmentTitle); err != nil {
			return nil, err
		}
		sub.Files, _ = s.listSubmissionFiles(ctx, sub.ID)
		out = append(out, sub)
	}
	return out, rows.Err()
}

func (s *PgStore) ListSubmissionsPaged(ctx context.Context, trackID string, limit, offset int) ([]domain.AssignmentSubmission, int, error) {
	limit, offset = ClampPage(limit, offset)
	var total int
	err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM assignment_submissions s
		JOIN assignments a ON a.id = s.assignment_id
		WHERE s.is_latest = TRUE AND ($1 = '' OR a.track_id::text = $1)
	`, trackID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := s.pool.Query(ctx, `
		SELECT s.id, s.assignment_id, s.student_id, s.version, s.description, s.submission_url, s.status, s.is_latest, s.submitted_at, s.created_at,
		       COALESCE(sp.full_name,''), a.track_id, a.title
		FROM assignment_submissions s
		JOIN assignments a ON a.id = s.assignment_id
		LEFT JOIN student_profiles sp ON sp.user_id = s.student_id
		WHERE s.is_latest = TRUE AND ($1 = '' OR a.track_id::text = $1)
		ORDER BY s.submitted_at DESC
		LIMIT $2 OFFSET $3
	`, trackID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.AssignmentSubmission{}
	for rows.Next() {
		var sub domain.AssignmentSubmission
		if err := rows.Scan(&sub.ID, &sub.AssignmentID, &sub.StudentID, &sub.Version, &sub.Description, &sub.SubmissionURL, &sub.Status, &sub.IsLatest, &sub.SubmittedAt, &sub.CreatedAt, &sub.StudentName, &sub.TrackID, &sub.AssignmentTitle); err != nil {
			return nil, 0, err
		}
		sub.Files, _ = s.listSubmissionFiles(ctx, sub.ID)
		out = append(out, sub)
	}
	return out, total, rows.Err()
}

func (s *PgStore) SaveEvaluation(ctx context.Context, eval domain.AssignmentEvaluation, hist domain.EvaluationHistory) (*domain.AssignmentEvaluation, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var maxVer int
	_ = tx.QueryRow(ctx, `SELECT COALESCE(MAX(version), 0) FROM assignment_evaluations WHERE assignment_id=$1 AND student_id=$2`, eval.AssignmentID, eval.StudentID).Scan(&maxVer)
	eval.Version = maxVer + 1
	hist.Version = eval.Version

	_, _ = tx.Exec(ctx, `UPDATE assignment_evaluations SET is_official = FALSE WHERE assignment_id=$1 AND student_id=$2`, eval.AssignmentID, eval.StudentID)

	rubricJSON, _ := json.Marshal(eval.RubricScores)
	_, err = tx.Exec(ctx, `
		INSERT INTO assignment_evaluations (
			id, submission_id, assignment_id, student_id, evaluator_id, marks_awarded, max_marks_snapshot,
			feedback, rubric_scores, status, version, is_official, is_override, override_reason, evaluated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,TRUE,$12,$13,$14)
	`, eval.ID, eval.SubmissionID, eval.AssignmentID, eval.StudentID, eval.EvaluatorID, eval.MarksAwarded, eval.MaxMarksSnapshot,
		eval.Feedback, rubricJSON, eval.Status, eval.Version, eval.IsOverride, eval.OverrideReason, eval.EvaluatedAt)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `UPDATE assignment_submissions SET status = $2 WHERE id = $1`, eval.SubmissionID, eval.Status)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO evaluation_history (
			id, evaluation_id, submission_id, assignment_id, student_id, actor_id, actor_role,
			previous_marks, new_marks, feedback, action_type, reason, version, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,NOW())
	`, hist.ID, eval.ID, hist.SubmissionID, hist.AssignmentID, hist.StudentID, hist.ActorID, hist.ActorRole,
		hist.PreviousMarks, hist.NewMarks, hist.Feedback, hist.ActionType, hist.Reason, hist.Version)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &eval, nil
}

func (s *PgStore) GetOfficialEvaluation(ctx context.Context, assignmentID, studentID string) (*domain.AssignmentEvaluation, error) {
	return s.scanEvaluation(ctx, `WHERE assignment_id = $1 AND student_id = $2 AND is_official = TRUE`, assignmentID, studentID)
}

func (s *PgStore) GetEvaluationByID(ctx context.Context, id string) (*domain.AssignmentEvaluation, error) {
	return s.scanEvaluation(ctx, `WHERE id = $1`, id)
}

func (s *PgStore) scanEvaluation(ctx context.Context, where string, args ...any) (*domain.AssignmentEvaluation, error) {
	var e domain.AssignmentEvaluation
	var rRaw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT id, submission_id, assignment_id, student_id, evaluator_id, marks_awarded, max_marks_snapshot,
		       feedback, rubric_scores, status, version, is_official, is_override, override_reason, evaluated_at
		FROM assignment_evaluations `+where+` LIMIT 1
	`, args...).Scan(&e.ID, &e.SubmissionID, &e.AssignmentID, &e.StudentID, &e.EvaluatorID, &e.MarksAwarded, &e.MaxMarksSnapshot,
		&e.Feedback, &rRaw, &e.Status, &e.Version, &e.IsOfficial, &e.IsOverride, &e.OverrideReason, &e.EvaluatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(rRaw, &e.RubricScores)
	return &e, nil
}

func (s *PgStore) ListEvaluationHistory(ctx context.Context, assignmentID, studentID string) ([]domain.EvaluationHistory, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, evaluation_id, submission_id, assignment_id, student_id, actor_id, actor_role,
		       previous_marks, new_marks, feedback, action_type, reason, version, created_at
		FROM evaluation_history
		WHERE assignment_id = $1 AND student_id = $2
		ORDER BY version DESC, created_at DESC
	`, assignmentID, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.EvaluationHistory
	for rows.Next() {
		var h domain.EvaluationHistory
		if err := rows.Scan(&h.ID, &h.EvaluationID, &h.SubmissionID, &h.AssignmentID, &h.StudentID, &h.ActorID, &h.ActorRole,
			&h.PreviousMarks, &h.NewMarks, &h.Feedback, &h.ActionType, &h.Reason, &h.Version, &h.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// Keep unused import guard clean
var _ = time.Now
