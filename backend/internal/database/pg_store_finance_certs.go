package database

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/tylosolution/platform/internal/domain"
)

func (s *PgStore) CreatePaymentOrder(ctx context.Context, ord domain.PaymentOrder) (*domain.PaymentOrder, error) {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO payment_orders (
			id, application_id, student_id, track_id, razorpay_order_id, amount_paise,
			currency, status, receipt_number, consent_accepted, consent_version, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
	`, ord.ID, ord.ApplicationID, ord.StudentID, ord.TrackID, ord.RazorpayOrderID, ord.AmountPaise,
		ord.Currency, ord.Status, ord.ReceiptNumber, ord.ConsentAccepted, ord.ConsentVersion, ord.CreatedAt, ord.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return s.GetPaymentOrderByID(ctx, ord.ID)
}

func (s *PgStore) GetPaymentOrderByID(ctx context.Context, id string) (*domain.PaymentOrder, error) {
	return s.scanPaymentOrder(ctx, `WHERE id = $1`, id)
}

func (s *PgStore) GetPaymentOrderByRazorpayID(ctx context.Context, rzpOrderID string) (*domain.PaymentOrder, error) {
	return s.scanPaymentOrder(ctx, `WHERE razorpay_order_id = $1`, rzpOrderID)
}

func (s *PgStore) scanPaymentOrder(ctx context.Context, where string, args ...any) (*domain.PaymentOrder, error) {
	var o domain.PaymentOrder
	err := s.pool.QueryRow(ctx, `
		SELECT id, application_id, student_id, track_id, razorpay_order_id, amount_paise,
		       currency, status, receipt_number, consent_accepted, consent_version, created_at, updated_at
		FROM payment_orders `+where, args...).Scan(
		&o.ID, &o.ApplicationID, &o.StudentID, &o.TrackID, &o.RazorpayOrderID, &o.AmountPaise,
		&o.Currency, &o.Status, &o.ReceiptNumber, &o.ConsentAccepted, &o.ConsentVersion, &o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &o, err
}

func (s *PgStore) UpdatePaymentOrderStatus(ctx context.Context, orderID string, status domain.PaymentStatus) error {
	_, err := s.pool.Exec(ctx, `UPDATE payment_orders SET status = $2, updated_at = NOW() WHERE id = $1`, orderID, status)
	return err
}

func (s *PgStore) CreatePaymentTransaction(ctx context.Context, ptx domain.PaymentTransaction) (*domain.PaymentTransaction, error) {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO payment_transactions (
			id, order_id, student_id, track_id, razorpay_order_id, razorpay_payment_id,
			razorpay_signature, amount_paise, currency, status, gateway_method, verified_at, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
	`, ptx.ID, ptx.OrderID, ptx.StudentID, ptx.TrackID, ptx.RazorpayOrderID, ptx.RazorpayPaymentID,
		ptx.RazorpaySignature, ptx.AmountPaise, ptx.Currency, ptx.Status, ptx.GatewayMethod, ptx.VerifiedAt, ptx.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return s.GetPaymentTransactionByID(ctx, ptx.ID)
}

func (s *PgStore) GetPaymentTransactionByID(ctx context.Context, id string) (*domain.PaymentTransaction, error) {
	return s.scanPaymentTx(ctx, `WHERE id = $1`, id)
}

func (s *PgStore) GetPaymentTransactionByOrderID(ctx context.Context, orderID string) (*domain.PaymentTransaction, error) {
	return s.scanPaymentTx(ctx, `WHERE order_id = $1 ORDER BY created_at DESC LIMIT 1`, orderID)
}

func (s *PgStore) scanPaymentTx(ctx context.Context, where string, args ...any) (*domain.PaymentTransaction, error) {
	var t domain.PaymentTransaction
	err := s.pool.QueryRow(ctx, `
		SELECT id, order_id, student_id, track_id, razorpay_order_id, razorpay_payment_id,
		       razorpay_signature, amount_paise, currency, status, gateway_method, verified_at, created_at
		FROM payment_transactions `+where, args...).Scan(
		&t.ID, &t.OrderID, &t.StudentID, &t.TrackID, &t.RazorpayOrderID, &t.RazorpayPaymentID,
		&t.RazorpaySignature, &t.AmountPaise, &t.Currency, &t.Status, &t.GatewayMethod, &t.VerifiedAt, &t.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &t, err
}

func (s *PgStore) ListStudentPayments(ctx context.Context, studentID string) ([]PaymentDetail, error) {
	return s.listPaymentsQuery(ctx, " WHERE po.student_id = $1", studentID)
}

func (s *PgStore) ListAllPayments(ctx context.Context) ([]PaymentDetail, error) {
	return s.listPaymentsQuery(ctx, "")
}

func (s *PgStore) listPaymentsQuery(ctx context.Context, where string, args ...any) ([]PaymentDetail, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT po.id, po.application_id, po.student_id, po.track_id, po.razorpay_order_id,
		       po.amount_paise, po.currency, po.status, po.receipt_number, po.consent_accepted,
		       po.consent_version, po.created_at, po.updated_at,
		       it.title, COALESCE(sp.full_name,'')
		FROM payment_orders po
		JOIN internship_tracks it ON it.id = po.track_id
		LEFT JOIN student_profiles sp ON sp.user_id = po.student_id
	`+where+" ORDER BY po.created_at DESC LIMIT 300", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []PaymentDetail
	for rows.Next() {
		var pd PaymentDetail
		if err := rows.Scan(
			&pd.Order.ID, &pd.Order.ApplicationID, &pd.Order.StudentID, &pd.Order.TrackID, &pd.Order.RazorpayOrderID,
			&pd.Order.AmountPaise, &pd.Order.Currency, &pd.Order.Status, &pd.Order.ReceiptNumber, &pd.Order.ConsentAccepted,
			&pd.Order.ConsentVersion, &pd.Order.CreatedAt, &pd.Order.UpdatedAt, &pd.TrackTitle, &pd.StudentName,
		); err != nil {
			return nil, err
		}
		if tx, err := s.GetPaymentTransactionByOrderID(ctx, pd.Order.ID); err == nil {
			pd.Transaction = tx
		}
		list = append(list, pd)
	}
	return list, rows.Err()
}

func (s *PgStore) RecordWebhookEventIfNew(ctx context.Context, eventID, eventType, rzpOrderID, rzpPaymentID string, payload map[string]any, sigValid bool) (bool, error) {
	pJSON, _ := json.Marshal(payload)
	ct, err := s.pool.Exec(ctx, `
		INSERT INTO payment_webhook_events (id, event_id, event_type, razorpay_order_id, razorpay_payment_id, payload, signature_valid, processed, processed_at, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,TRUE,NOW(),NOW())
		ON CONFLICT (event_id) DO NOTHING
	`, uuid.NewString(), eventID, eventType, rzpOrderID, rzpPaymentID, pJSON, sigValid)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() > 0, nil
}

func (s *PgStore) CreateRefundRequest(ctx context.Context, req domain.RefundRequest) (*domain.RefundRequest, error) {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO refund_requests (id, transaction_id, order_id, student_id, requested_amount_paise, reason, status, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`, req.ID, req.TransactionID, req.OrderID, req.StudentID, req.RequestedAmountPaise, req.Reason, req.Status, req.CreatedAt)
	if err != nil {
		return nil, err
	}
	return s.GetRefundRequestByID(ctx, req.ID)
}

func (s *PgStore) GetRefundRequestByID(ctx context.Context, id string) (*domain.RefundRequest, error) {
	var r domain.RefundRequest
	err := s.pool.QueryRow(ctx, `
		SELECT id, transaction_id, order_id, student_id, requested_amount_paise, reason, status,
		       COALESCE(reviewed_by::text,''), review_reason, reviewed_at, created_at
		FROM refund_requests WHERE id = $1
	`, id).Scan(&r.ID, &r.TransactionID, &r.OrderID, &r.StudentID, &r.RequestedAmountPaise, &r.Reason, &r.Status,
		&r.ReviewedBy, &r.ReviewReason, &r.ReviewedAt, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &r, err
}

func (s *PgStore) ListRefundRequests(ctx context.Context, studentID string) ([]domain.RefundRequest, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, transaction_id, order_id, student_id, requested_amount_paise, reason, status,
		       COALESCE(reviewed_by::text,''), review_reason, reviewed_at, created_at
		FROM refund_requests
		WHERE ($1 = '' OR student_id::text = $1)
		ORDER BY created_at DESC
	`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.RefundRequest
	for rows.Next() {
		var r domain.RefundRequest
		if err := rows.Scan(&r.ID, &r.TransactionID, &r.OrderID, &r.StudentID, &r.RequestedAmountPaise, &r.Reason, &r.Status,
			&r.ReviewedBy, &r.ReviewReason, &r.ReviewedAt, &r.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

func (s *PgStore) UpdateRefundRequestStatus(ctx context.Context, id, status, reviewedBy, reviewReason string, rtx *domain.RefundTransaction) (*domain.RefundRequest, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `
		UPDATE refund_requests SET status=$2, reviewed_by=$3, review_reason=$4, reviewed_at=NOW() WHERE id=$1
	`, id, status, reviewedBy, reviewReason)
	if err != nil {
		return nil, err
	}
	if rtx != nil {
		_, err = tx.Exec(ctx, `
			INSERT INTO refund_transactions (id, refund_request_id, transaction_id, razorpay_refund_id, amount_paise, status, processed_at, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		`, rtx.ID, rtx.RefundRequestID, rtx.TransactionID, rtx.RazorpayRefundID, rtx.AmountPaise, rtx.Status, rtx.ProcessedAt, rtx.CreatedAt)
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetRefundRequestByID(ctx, id)
}

func (s *PgStore) GetCertificateConfig(ctx context.Context, trackID *string) (*domain.CertificateConfig, error) {
	var cfg domain.CertificateConfig
	var q string
	var args []any
	if trackID != nil && *trackID != "" {
		q = `SELECT id, track_id::text, diamond_min, gold_min, silver_min, bronze_min, min_passing_percentage, require_all_mandatory_modules, require_all_mandatory_assignments, COALESCE(updated_by::text,''), updated_at FROM certificate_configurations WHERE track_id = $1`
		args = []any{*trackID}
	} else {
		q = `SELECT id, track_id::text, diamond_min, gold_min, silver_min, bronze_min, min_passing_percentage, require_all_mandatory_modules, require_all_mandatory_assignments, COALESCE(updated_by::text,''), updated_at FROM certificate_configurations WHERE track_id IS NULL LIMIT 1`
	}
	err := s.pool.QueryRow(ctx, q, args...).Scan(
		&cfg.ID, &cfg.TrackID, &cfg.DiamondMin, &cfg.GoldMin, &cfg.SilverMin, &cfg.BronzeMin,
		&cfg.MinPassingPercentage, &cfg.RequireAllMandatoryModules, &cfg.RequireAllMandatoryAssignments, &cfg.UpdatedBy, &cfg.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		if trackID != nil && *trackID != "" {
			return s.GetCertificateConfig(ctx, nil)
		}
		return &domain.CertificateConfig{
			DiamondMin:                     90,
			GoldMin:                        80,
			SilverMin:                      65,
			BronzeMin:                      40,
			MinPassingPercentage:           40,
			RequireAllMandatoryModules:     true,
			RequireAllMandatoryAssignments: true,
		}, nil
	}
	return &cfg, err
}

func (s *PgStore) UpsertCertificateConfig(ctx context.Context, cfg domain.CertificateConfig) (*domain.CertificateConfig, error) {
	if cfg.ID == "" {
		cfg.ID = uuid.NewString()
	}
	var updatedBy any
	if cfg.UpdatedBy != "" {
		updatedBy = cfg.UpdatedBy
	}
	if cfg.TrackID == nil || *cfg.TrackID == "" {
		ct, err := s.pool.Exec(ctx, `
			UPDATE certificate_configurations SET
				diamond_min=$1, gold_min=$2, silver_min=$3, bronze_min=$4, min_passing_percentage=$5,
				require_all_mandatory_modules=$6, require_all_mandatory_assignments=$7, updated_by=$8, updated_at=NOW()
			WHERE track_id IS NULL
		`, cfg.DiamondMin, cfg.GoldMin, cfg.SilverMin, cfg.BronzeMin, cfg.MinPassingPercentage, cfg.RequireAllMandatoryModules, cfg.RequireAllMandatoryAssignments, updatedBy)
		if err != nil {
			return nil, err
		}
		if ct.RowsAffected() == 0 {
			_, err = s.pool.Exec(ctx, `
				INSERT INTO certificate_configurations (id, track_id, diamond_min, gold_min, silver_min, bronze_min, min_passing_percentage, require_all_mandatory_modules, require_all_mandatory_assignments, updated_by, updated_at)
				VALUES ($1,NULL,$2,$3,$4,$5,$6,$7,$8,$9,NOW())
			`, cfg.ID, cfg.DiamondMin, cfg.GoldMin, cfg.SilverMin, cfg.BronzeMin, cfg.MinPassingPercentage, cfg.RequireAllMandatoryModules, cfg.RequireAllMandatoryAssignments, updatedBy)
			if err != nil {
				return nil, err
			}
		}
		return s.GetCertificateConfig(ctx, nil)
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO certificate_configurations (id, track_id, diamond_min, gold_min, silver_min, bronze_min, min_passing_percentage, require_all_mandatory_modules, require_all_mandatory_assignments, updated_by, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,NOW())
		ON CONFLICT (track_id) DO UPDATE SET
			diamond_min=EXCLUDED.diamond_min, gold_min=EXCLUDED.gold_min, silver_min=EXCLUDED.silver_min,
			bronze_min=EXCLUDED.bronze_min, min_passing_percentage=EXCLUDED.min_passing_percentage,
			require_all_mandatory_modules=EXCLUDED.require_all_mandatory_modules,
			require_all_mandatory_assignments=EXCLUDED.require_all_mandatory_assignments,
			updated_by=EXCLUDED.updated_by, updated_at=NOW()
	`, cfg.ID, *cfg.TrackID, cfg.DiamondMin, cfg.GoldMin, cfg.SilverMin, cfg.BronzeMin, cfg.MinPassingPercentage, cfg.RequireAllMandatoryModules, cfg.RequireAllMandatoryAssignments, updatedBy)
	if err != nil {
		return nil, err
	}
	return s.GetCertificateConfig(ctx, cfg.TrackID)
}

func (s *PgStore) CreateCertificate(ctx context.Context, cert domain.Certificate, reason string) (*domain.Certificate, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	condJSON, _ := json.Marshal(cert.OutstandingConditions)
	_, err = tx.Exec(ctx, `
		INSERT INTO certificates (
			id, cid, student_id, track_id, application_id, student_name_snapshot, track_title_snapshot,
			duration_snapshot, final_percentage, achievement_level, status, is_early_override,
			early_override_reason, outstanding_conditions, issued_by, issued_at, storage_key,
			verification_url, version, superseded_by_id
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20)
	`, cert.ID, cert.CID, cert.StudentID, cert.TrackID, cert.ApplicationID, cert.StudentNameSnapshot, cert.TrackTitleSnapshot,
		cert.DurationSnapshot, cert.FinalPercentage, cert.AchievementLevel, cert.Status, cert.IsEarlyOverride,
		cert.EarlyOverrideReason, condJSON, cert.IssuedBy, cert.IssuedAt, cert.StorageKey, cert.VerificationURL, cert.Version, cert.SupersededByID)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO certificate_versions (id, certificate_id, cid, version, storage_key, final_percentage, achievement_level, issued_by, reason, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW())
	`, uuid.NewString(), cert.ID, cert.CID, cert.Version, cert.StorageKey, cert.FinalPercentage, cert.AchievementLevel, cert.IssuedBy, reason)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetCertificateByID(ctx, cert.ID)
}

func (s *PgStore) GetCertificateByCID(ctx context.Context, cid string) (*domain.Certificate, error) {
	return s.scanCertificate(ctx, `WHERE cid = $1`, cid)
}

func (s *PgStore) GetCertificateByID(ctx context.Context, id string) (*domain.Certificate, error) {
	return s.scanCertificate(ctx, `WHERE id = $1`, id)
}

func (s *PgStore) scanCertificate(ctx context.Context, where string, args ...any) (*domain.Certificate, error) {
	var c domain.Certificate
	var condRaw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT id, cid, student_id, track_id, application_id, student_name_snapshot, track_title_snapshot,
		       duration_snapshot, final_percentage, achievement_level, status, is_early_override,
		       early_override_reason, outstanding_conditions, issued_by, issued_at, storage_key,
		       verification_url, version, superseded_by_id::text
		FROM certificates `+where, args...).Scan(
		&c.ID, &c.CID, &c.StudentID, &c.TrackID, &c.ApplicationID, &c.StudentNameSnapshot, &c.TrackTitleSnapshot,
		&c.DurationSnapshot, &c.FinalPercentage, &c.AchievementLevel, &c.Status, &c.IsEarlyOverride,
		&c.EarlyOverrideReason, &condRaw, &c.IssuedBy, &c.IssuedAt, &c.StorageKey, &c.VerificationURL, &c.Version, &c.SupersededByID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(condRaw, &c.OutstandingConditions)
	return &c, nil
}

func (s *PgStore) ListStudentCertificates(ctx context.Context, studentID string) ([]domain.Certificate, error) {
	return s.listCertsQuery(ctx, `WHERE student_id = $1 ORDER BY issued_at DESC`, studentID)
}

func (s *PgStore) ListAllCertificates(ctx context.Context) ([]domain.Certificate, error) {
	return s.listCertsQuery(ctx, `ORDER BY issued_at DESC LIMIT 300`)
}

func (s *PgStore) listCertsQuery(ctx context.Context, tail string, args ...any) ([]domain.Certificate, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, cid, student_id, track_id, application_id, student_name_snapshot, track_title_snapshot,
		       duration_snapshot, final_percentage, achievement_level, status, is_early_override,
		       early_override_reason, outstanding_conditions, issued_by, issued_at, storage_key,
		       verification_url, version, superseded_by_id::text
		FROM certificates `+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Certificate
	for rows.Next() {
		var c domain.Certificate
		var condRaw []byte
		if err := rows.Scan(
			&c.ID, &c.CID, &c.StudentID, &c.TrackID, &c.ApplicationID, &c.StudentNameSnapshot, &c.TrackTitleSnapshot,
			&c.DurationSnapshot, &c.FinalPercentage, &c.AchievementLevel, &c.Status, &c.IsEarlyOverride,
			&c.EarlyOverrideReason, &condRaw, &c.IssuedBy, &c.IssuedAt, &c.StorageKey, &c.VerificationURL, &c.Version, &c.SupersededByID,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(condRaw, &c.OutstandingConditions)
		list = append(list, c)
	}
	return list, rows.Err()
}

func (s *PgStore) RevokeCertificate(ctx context.Context, certID, revokedBy, reason string) (*domain.Certificate, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var cid string
	err = tx.QueryRow(ctx, `UPDATE certificates SET status = 'REVOKED' WHERE id = $1 RETURNING cid`, certID).Scan(&cid)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO certificate_revocation_history (id, certificate_id, cid, revoked_by, reason, revoked_at)
		VALUES ($1,$2,$3,$4,$5,NOW())
	`, uuid.NewString(), certID, cid, revokedBy, reason)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetCertificateByID(ctx, certID)
}

func (s *PgStore) SupersedeCertificate(ctx context.Context, oldCertID, newCertID string) error {
	_, err := s.pool.Exec(ctx, `UPDATE certificates SET status = 'SUPERSEDED', superseded_by_id = $2 WHERE id = $1`, oldCertID, newCertID)
	return err
}

func (s *PgStore) GetLatestRevocation(ctx context.Context, certID string) (string, *time.Time, error) {
	var reason string
	var at time.Time
	err := s.pool.QueryRow(ctx, `SELECT reason, revoked_at FROM certificate_revocation_history WHERE certificate_id = $1 ORDER BY revoked_at DESC LIMIT 1`, certID).Scan(&reason, &at)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	return reason, &at, nil
}

func (s *PgStore) LogCertificateVerification(ctx context.Context, cid string, certID *string, status domain.CertificateStatus, ip, ua string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO certificate_verification_logs (id, cid, certificate_id, result_status, ip_address, user_agent, verified_at)
		VALUES ($1,$2,$3,$4,$5,$6,NOW())
	`, uuid.NewString(), cid, certID, status, ip, ua)
	return err
}

func (s *PgStore) ListActivePolicies(ctx context.Context) ([]domain.PolicyVersion, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT pv.id, pv.policy_type, lp.title, pv.version, pv.content_markdown, pv.effective_from, pv.is_active
		FROM policy_versions pv
		JOIN legal_policies lp ON lp.id = pv.policy_id
		WHERE pv.is_active = TRUE
		ORDER BY pv.policy_type ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.PolicyVersion
	for rows.Next() {
		var pv domain.PolicyVersion
		if err := rows.Scan(&pv.ID, &pv.PolicyType, &pv.Title, &pv.Version, &pv.ContentMarkdown, &pv.EffectiveFrom, &pv.IsActive); err != nil {
			return nil, err
		}
		list = append(list, pv)
	}
	return list, rows.Err()
}

func (s *PgStore) UpsertPolicyVersion(ctx context.Context, pv domain.PolicyVersion, actorID string) (*domain.PolicyVersion, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var policyID string
	err = tx.QueryRow(ctx, `SELECT id FROM legal_policies WHERE policy_type = $1`, pv.PolicyType).Scan(&policyID)
	if err != nil {
		return nil, err
	}
	_, _ = tx.Exec(ctx, `UPDATE policy_versions SET is_active = FALSE WHERE policy_type = $1`, pv.PolicyType)
	if pv.ID == "" {
		pv.ID = uuid.NewString()
	}
	var actor any
	if actorID != "" {
		actor = actorID
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO policy_versions (id, policy_id, policy_type, version, content_markdown, effective_from, is_active, created_by, created_at)
		VALUES ($1,$2,$3,$4,$5,NOW(),TRUE,$6,NOW())
	`, pv.ID, policyID, pv.PolicyType, pv.Version, pv.ContentMarkdown, actor)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	pv.IsActive = true
	return &pv, nil
}

func (s *PgStore) RecordConsent(ctx context.Context, c domain.UserConsent) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO user_consents (id, user_id, policy_type, policy_version, purpose, ip_address, user_agent, accepted_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`, c.ID, c.UserID, c.PolicyType, c.PolicyVersion, c.Purpose, c.IPAddress, c.UserAgent, c.AcceptedAt)
	return err
}

func (s *PgStore) CreateDataAccessRequest(ctx context.Context, req domain.DataAccessRequest) (*domain.DataAccessRequest, error) {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO data_access_requests (id, user_id, request_type, details, status, created_at)
		VALUES ($1,$2,$3,$4,$5,$6)
	`, req.ID, req.UserID, req.RequestType, req.Details, req.Status, req.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (s *PgStore) ListDataAccessRequests(ctx context.Context, userID string) ([]domain.DataAccessRequest, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id, request_type, details, status, admin_notes, COALESCE(handled_by::text,''), handled_at, created_at
		FROM data_access_requests WHERE ($1 = '' OR user_id::text = $1) ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.DataAccessRequest
	for rows.Next() {
		var r domain.DataAccessRequest
		if err := rows.Scan(&r.ID, &r.UserID, &r.RequestType, &r.Details, &r.Status, &r.AdminNotes, &r.HandledBy, &r.HandledAt, &r.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

func (s *PgStore) UpdateDataAccessRequest(ctx context.Context, id, status, notes, handledBy string) (*domain.DataAccessRequest, error) {
	var r domain.DataAccessRequest
	err := s.pool.QueryRow(ctx, `
		UPDATE data_access_requests SET status=$2, admin_notes=$3, handled_by=$4, handled_at=NOW()
		WHERE id=$1
		RETURNING id, user_id, request_type, details, status, admin_notes, COALESCE(handled_by::text,''), handled_at, created_at
	`, id, status, notes, handledBy).Scan(&r.ID, &r.UserID, &r.RequestType, &r.Details, &r.Status, &r.AdminNotes, &r.HandledBy, &r.HandledAt, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &r, err
}

func (s *PgStore) AppendAuditLog(ctx context.Context, entry domain.AuditLog) error {
	oldJSON, _ := json.Marshal(entry.OldValues)
	newJSON, _ := json.Marshal(entry.NewValues)
	var actor any
	if entry.ActorID != "" {
		actor = entry.ActorID
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO audit_logs (id, actor_id, actor_role, action, entity_type, entity_id, old_values, new_values, reason, ip_address, request_id, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
	`, entry.ID, actor, entry.ActorRole, entry.Action, entry.EntityType, entry.EntityID, oldJSON, newJSON, entry.Reason, entry.IPAddress, entry.RequestID, entry.CreatedAt)
	return err
}

func (s *PgStore) ListAuditLogs(ctx context.Context, limit int) ([]domain.AuditLog, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, COALESCE(actor_id::text,''), actor_role, action, entity_type, entity_id,
		       old_values, new_values, reason, ip_address, request_id, created_at
		FROM audit_logs ORDER BY created_at DESC LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.AuditLog
	for rows.Next() {
		var a domain.AuditLog
		var oldRaw, newRaw []byte
		if err := rows.Scan(&a.ID, &a.ActorID, &a.ActorRole, &a.Action, &a.EntityType, &a.EntityID, &oldRaw, &newRaw, &a.Reason, &a.IPAddress, &a.RequestID, &a.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(oldRaw, &a.OldValues)
		_ = json.Unmarshal(newRaw, &a.NewValues)
		list = append(list, a)
	}
	return list, rows.Err()
}

func (s *PgStore) ListCMSContents(ctx context.Context) ([]domain.CMSContent, error) {
	rows, err := s.pool.Query(ctx, `SELECT section_key, title, content, is_published, updated_at FROM cms_contents ORDER BY section_key ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.CMSContent
	for rows.Next() {
		var c domain.CMSContent
		var raw []byte
		if err := rows.Scan(&c.SectionKey, &c.Title, &raw, &c.IsPublished, &c.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(raw, &c.Content)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *PgStore) UpsertCMSContent(ctx context.Context, cms domain.CMSContent, actorID string) (*domain.CMSContent, error) {
	raw, _ := json.Marshal(cms.Content)
	var actor any
	if actorID != "" {
		actor = actorID
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO cms_contents (id, section_key, title, content, is_published, updated_by, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,NOW())
		ON CONFLICT (section_key) DO UPDATE SET
			title=EXCLUDED.title, content=EXCLUDED.content, is_published=EXCLUDED.is_published, updated_by=EXCLUDED.updated_by, updated_at=NOW()
	`, uuid.NewString(), cms.SectionKey, cms.Title, raw, cms.IsPublished, actor)
	if err != nil {
		return nil, err
	}
	cms.UpdatedAt = time.Now().UTC()
	return &cms, nil
}

func (s *PgStore) CreateContactEnquiry(ctx context.Context, eq domain.ContactEnquiry) (*domain.ContactEnquiry, error) {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO contact_enquiries (id, full_name, email, phone, subject, message, status, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`, eq.ID, eq.FullName, eq.Email, eq.Phone, eq.Subject, eq.Message, eq.Status, eq.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &eq, nil
}

func (s *PgStore) ListContactEnquiries(ctx context.Context) ([]domain.ContactEnquiry, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, full_name, email, phone, subject, message, status, created_at FROM contact_enquiries ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.ContactEnquiry
	for rows.Next() {
		var e domain.ContactEnquiry
		if err := rows.Scan(&e.ID, &e.FullName, &e.Email, &e.Phone, &e.Subject, &e.Message, &e.Status, &e.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, rows.Err()
}

func (s *PgStore) SaveFileMetadata(ctx context.Context, storageKey, ownerID, category, origName, mimeType string, size int64, sha256 string, isPrivate bool) error {
	var owner any
	if ownerID != "" {
		owner = ownerID
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO file_metadata (id, storage_key, owner_id, category, original_filename, mime_type, file_size_bytes, sha256, is_private, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW())
		ON CONFLICT (storage_key) DO NOTHING
	`, uuid.NewString(), storageKey, owner, category, origName, mimeType, size, sha256, isPrivate)
	return err
}

func (s *PgStore) GetFileMetadata(ctx context.Context, storageKey string) (*FileMeta, error) {
	var fm FileMeta
	err := s.pool.QueryRow(ctx, `
		SELECT storage_key, COALESCE(owner_id::text,''), category, original_filename, mime_type, file_size_bytes, is_private
		FROM file_metadata WHERE storage_key = $1
	`, storageKey).Scan(&fm.StorageKey, &fm.OwnerID, &fm.Category, &fm.OriginalFilename, &fm.MimeType, &fm.FileSizeBytes, &fm.IsPrivate)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &fm, err
}

func (s *PgStore) GetAdminAnalytics(ctx context.Context) (*AdminAnalytics, error) {
	var a AdminAnalytics
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE role='STUDENT'`).Scan(&a.TotalStudents)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE role='STUDENT' AND account_status='ACTIVE'`).Scan(&a.ActiveStudents)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM internship_tracks`).Scan(&a.TotalTracks)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM internship_tracks WHERE status='PUBLISHED'`).Scan(&a.PublishedTracks)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM track_applications WHERE status IN ('SUBMITTED','PAYMENT_PENDING','PAYMENT_SUCCESSFUL','UNDER_REVIEW')`).Scan(&a.PendingApplications)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM track_applications WHERE status='ACCEPTED'`).Scan(&a.AcceptedApplications)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM track_applications WHERE status='REJECTED'`).Scan(&a.RejectedApplications)
	_ = s.pool.QueryRow(ctx, `SELECT COALESCE(SUM(amount_paise),0) FROM payment_transactions WHERE status='CAPTURED'`).Scan(&a.TotalRevenuePaise)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM payment_orders WHERE status IN ('CREATED','PENDING')`).Scan(&a.PendingPayments)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM refund_transactions`).Scan(&a.RefundsCount)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM assignment_submissions WHERE is_latest=TRUE AND status IN ('SUBMITTED','RESUBMITTED','UNDER_EVALUATION')`).Scan(&a.PendingEvaluations)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM certificates WHERE status='VALID'`).Scan(&a.CertificatesIssued)
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM certificates WHERE status='REVOKED'`).Scan(&a.CertificatesRevoked)
	return &a, nil
}
