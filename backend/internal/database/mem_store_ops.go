package database

import (
	"context"
	"sort"
	"time"

	"github.com/tylosolution/platform/internal/domain"
)

func (m *MemStore) CreateApplication(_ context.Context, app domain.TrackApplication) (*domain.TrackApplication, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ex := range m.applications {
		if ex.TrackID == app.TrackID && ex.StudentID == app.StudentID && !ex.AllowReapply && ex.Status != domain.AppWithdrawn && ex.Status != domain.AppCancelled {
			return nil, ErrDuplicateApp
		}
	}
	m.hydrateApp(&app)
	m.applications[app.ID] = app
	return &app, nil
}

func (m *MemStore) hydrateApp(app *domain.TrackApplication) {
	if tr, ok := m.tracks[app.TrackID]; ok {
		app.TrackTitle = tr.Title
	}
	if sp, ok := m.studentProfiles[app.StudentID]; ok {
		app.StudentName = sp.FullName
	}
	if u, ok := m.users[app.StudentID]; ok {
		app.StudentEmail = u.Email
	}
}

func (m *MemStore) GetApplicationByID(_ context.Context, id string) (*domain.TrackApplication, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	a, ok := m.applications[id]
	if !ok {
		return nil, ErrNotFound
	}
	m.hydrateApp(&a)
	return &a, nil
}

func (m *MemStore) GetStudentTrackApplication(_ context.Context, studentID, trackID string) (*domain.TrackApplication, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, a := range m.applications {
		if a.StudentID == studentID && a.TrackID == trackID && a.Status != domain.AppWithdrawn && a.Status != domain.AppCancelled {
			m.hydrateApp(&a)
			return &a, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemStore) ListStudentApplications(_ context.Context, studentID string) ([]domain.TrackApplication, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.TrackApplication
	for _, a := range m.applications {
		if a.StudentID == studentID {
			m.hydrateApp(&a)
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (m *MemStore) ListApplications(_ context.Context, trackID, status string) ([]domain.TrackApplication, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.TrackApplication
	for _, a := range m.applications {
		if trackID != "" && a.TrackID != trackID {
			continue
		}
		if status != "" && string(a.Status) != status {
			continue
		}
		m.hydrateApp(&a)
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (m *MemStore) UpdateApplicationStatus(_ context.Context, appID string, toStatus domain.ApplicationStatus, changedBy, reason, adminNotes string, paymentExempt *bool, exemptionReason string) (*domain.TrackApplication, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.applications[appID]
	if !ok {
		return nil, ErrNotFound
	}
	now := time.Now().UTC()
	a.Status = toStatus
	if adminNotes != "" {
		a.AdminNotes = adminNotes
	}
	if paymentExempt != nil {
		a.PaymentExempt = *paymentExempt
	}
	if exemptionReason != "" {
		a.ExemptionReason = exemptionReason
	}
	if toStatus == domain.AppAccepted || toStatus == domain.AppRejected || toStatus == domain.AppWaitlisted {
		a.ReviewedBy = changedBy
		a.ReviewedAt = &now
	}
	a.UpdatedAt = now
	m.applications[appID] = a
	m.hydrateApp(&a)
	return &a, nil
}

func (m *MemStore) CreateOfferLetter(_ context.Context, ol domain.OfferLetter) (*domain.OfferLetter, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.offerLetters[ol.ApplicationID] = ol
	return &ol, nil
}

func (m *MemStore) GetOfferLetterByApplication(_ context.Context, appID string) (*domain.OfferLetter, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ol, ok := m.offerLetters[appID]
	if !ok {
		return nil, ErrNotFound
	}
	return &ol, nil
}

func (m *MemStore) ListModulesByTrack(_ context.Context, trackID string, includeArchived bool) ([]domain.CourseModule, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.CourseModule
	for _, mod := range m.modules {
		if mod.TrackID != trackID {
			continue
		}
		if !includeArchived && mod.IsArchived {
			continue
		}
		out = append(out, mod)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DisplayOrder < out[j].DisplayOrder })
	return out, nil
}

func (m *MemStore) GetModuleByID(_ context.Context, moduleID string) (*domain.CourseModule, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	mod, ok := m.modules[moduleID]
	if !ok {
		return nil, ErrNotFound
	}
	return &mod, nil
}

func (m *MemStore) CreateModule(_ context.Context, mod domain.CourseModule, resources []domain.ModuleResource) (*domain.CourseModule, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	mod.Version = 1
	mod.Resources = resources
	m.modules[mod.ID] = mod
	return &mod, nil
}

func (m *MemStore) UpdateModule(_ context.Context, mod domain.CourseModule, resources []domain.ModuleResource, _, _ string) (*domain.CourseModule, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ex, ok := m.modules[mod.ID]
	if !ok {
		return nil, ErrNotFound
	}
	mod.Version = ex.Version + 1
	if resources != nil {
		mod.Resources = resources
	} else {
		mod.Resources = ex.Resources
	}
	mod.UpdatedAt = time.Now().UTC()
	m.modules[mod.ID] = mod
	return &mod, nil
}

func (m *MemStore) RecordModuleAccess(_ context.Context, studentID, moduleID string) (*domain.ModuleProgress, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := studentID + ":" + moduleID
	now := time.Now().UTC()
	mp, ok := m.moduleProgress[k]
	if !ok {
		mp = domain.ModuleProgress{
			ID: moduleID + "-" + studentID, ModuleID: moduleID, StudentID: studentID,
			Status: domain.ModuleInProgress, FirstAccessedAt: &now, LastAccessedAt: &now, AccessCount: 1,
		}
	} else {
		if mp.Status != domain.ModuleCompleted {
			mp.Status = domain.ModuleInProgress
		}
		if mp.FirstAccessedAt == nil {
			mp.FirstAccessedAt = &now
		}
		mp.LastAccessedAt = &now
		mp.AccessCount++
	}
	m.moduleProgress[k] = mp
	return &mp, nil
}

func (m *MemStore) MarkModuleCompleted(_ context.Context, studentID, moduleID string, version int) (*domain.ModuleProgress, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := studentID + ":" + moduleID
	now := time.Now().UTC()
	mp, ok := m.moduleProgress[k]
	if !ok {
		mp = domain.ModuleProgress{
			ID: moduleID + "-" + studentID, ModuleID: moduleID, StudentID: studentID,
			FirstAccessedAt: &now, AccessCount: 1,
		}
	}
	mp.Status = domain.ModuleCompleted
	if mp.CompletedAt == nil {
		mp.CompletedAt = &now
		mp.CompletedModuleVersion = &version
	}
	mp.LastAccessedAt = &now
	m.moduleProgress[k] = mp
	return &mp, nil
}

func (m *MemStore) ListModuleProgress(_ context.Context, studentID, trackID string) ([]domain.ModuleProgress, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.ModuleProgress
	for _, mp := range m.moduleProgress {
		if mp.StudentID == studentID {
			if mod, ok := m.modules[mp.ModuleID]; ok && mod.TrackID == trackID {
				out = append(out, mp)
			}
		}
	}
	return out, nil
}

func (m *MemStore) ListAssignmentsByTrack(_ context.Context, trackID string, includeInactive bool) ([]domain.Assignment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.Assignment
	for _, a := range m.assignments {
		if a.TrackID != trackID {
			continue
		}
		if !includeInactive && !a.IsActive {
			continue
		}
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AssignmentNumber < out[j].AssignmentNumber })
	return out, nil
}

func (m *MemStore) GetAssignmentByID(_ context.Context, id string) (*domain.Assignment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	a, ok := m.assignments[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &a, nil
}

func (m *MemStore) CreateAssignment(_ context.Context, a domain.Assignment, rubrics []domain.AssignmentRubric) (*domain.Assignment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a.Rubrics = rubrics
	m.assignments[a.ID] = a
	return &a, nil
}

func (m *MemStore) UpdateAssignment(_ context.Context, a domain.Assignment) (*domain.Assignment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.assignments[a.ID]; !ok {
		return nil, ErrNotFound
	}
	a.UpdatedAt = time.Now().UTC()
	m.assignments[a.ID] = a
	return &a, nil
}

func (m *MemStore) CreateSubmission(_ context.Context, sub domain.AssignmentSubmission, files []domain.SubmissionFile) (*domain.AssignmentSubmission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	maxVer := 0
	for id, s := range m.submissions {
		if s.AssignmentID == sub.AssignmentID && s.StudentID == sub.StudentID {
			if s.Version > maxVer {
				maxVer = s.Version
			}
			s.IsLatest = false
			m.submissions[id] = s
		}
	}
	sub.Version = maxVer + 1
	if sub.Version > 1 {
		sub.Status = domain.SubResubmitted
	}
	sub.IsLatest = true
	sub.Files = files
	if a, ok := m.assignments[sub.AssignmentID]; ok {
		sub.TrackID = a.TrackID
		sub.AssignmentTitle = a.Title
	}
	if sp, ok := m.studentProfiles[sub.StudentID]; ok {
		sub.StudentName = sp.FullName
	}
	m.submissions[sub.ID] = sub
	return &sub, nil
}

func (m *MemStore) GetSubmissionByID(_ context.Context, id string) (*domain.AssignmentSubmission, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.submissions[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &s, nil
}

func (m *MemStore) ListStudentSubmissions(_ context.Context, studentID, assignmentID string) ([]domain.AssignmentSubmission, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.AssignmentSubmission
	for _, s := range m.submissions {
		if s.StudentID == studentID && (assignmentID == "" || s.AssignmentID == assignmentID) {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version > out[j].Version })
	return out, nil
}

func (m *MemStore) ListTrackSubmissions(_ context.Context, trackID string) ([]domain.AssignmentSubmission, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.AssignmentSubmission
	for _, s := range m.submissions {
		if s.IsLatest && s.TrackID == trackID {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SubmittedAt.After(out[j].SubmittedAt) })
	return out, nil
}

func (m *MemStore) ListSubmissionsPaged(_ context.Context, trackID string, limit, offset int) ([]domain.AssignmentSubmission, int, error) {
	limit, offset = ClampPage(limit, offset)
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.AssignmentSubmission
	for _, s := range m.submissions {
		if !s.IsLatest {
			continue
		}
		if trackID != "" && s.TrackID != trackID {
			continue
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SubmittedAt.After(out[j].SubmittedAt) })
	total := len(out)
	if offset >= total {
		return []domain.AssignmentSubmission{}, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return out[offset:end], total, nil
}

func (m *MemStore) SaveEvaluation(_ context.Context, eval domain.AssignmentEvaluation, hist domain.EvaluationHistory) (*domain.AssignmentEvaluation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	maxVer := 0
	for id, e := range m.evaluations {
		if e.AssignmentID == eval.AssignmentID && e.StudentID == eval.StudentID {
			if e.Version > maxVer {
				maxVer = e.Version
			}
			e.IsOfficial = false
			m.evaluations[id] = e
		}
	}
	eval.Version = maxVer + 1
	eval.IsOfficial = true
	hist.Version = eval.Version
	m.evaluations[eval.ID] = eval
	if sub, ok := m.submissions[eval.SubmissionID]; ok {
		sub.Status = eval.Status
		m.submissions[sub.ID] = sub
	}
	m.evaluationHistory = append(m.evaluationHistory, hist)
	return &eval, nil
}

func (m *MemStore) GetOfficialEvaluation(_ context.Context, assignmentID, studentID string) (*domain.AssignmentEvaluation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, e := range m.evaluations {
		if e.AssignmentID == assignmentID && e.StudentID == studentID && e.IsOfficial {
			return &e, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemStore) GetEvaluationByID(_ context.Context, id string) (*domain.AssignmentEvaluation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	e, ok := m.evaluations[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &e, nil
}

func (m *MemStore) ListEvaluationHistory(_ context.Context, assignmentID, studentID string) ([]domain.EvaluationHistory, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.EvaluationHistory
	for _, h := range m.evaluationHistory {
		if h.AssignmentID == assignmentID && h.StudentID == studentID {
			out = append(out, h)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version > out[j].Version })
	return out, nil
}

func (m *MemStore) CreatePaymentOrder(_ context.Context, ord domain.PaymentOrder) (*domain.PaymentOrder, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.paymentOrders[ord.ID] = ord
	return &ord, nil
}

func (m *MemStore) GetPaymentOrderByID(_ context.Context, id string) (*domain.PaymentOrder, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	o, ok := m.paymentOrders[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &o, nil
}

func (m *MemStore) GetPaymentOrderByRazorpayID(_ context.Context, rzpOrderID string) (*domain.PaymentOrder, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, o := range m.paymentOrders {
		if o.RazorpayOrderID == rzpOrderID {
			return &o, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemStore) UpdatePaymentOrderStatus(_ context.Context, orderID string, status domain.PaymentStatus) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.paymentOrders[orderID]
	if !ok {
		return ErrNotFound
	}
	o.Status = status
	o.UpdatedAt = time.Now().UTC()
	m.paymentOrders[orderID] = o
	return nil
}

func (m *MemStore) CreatePaymentTransaction(_ context.Context, tx domain.PaymentTransaction) (*domain.PaymentTransaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ex := range m.paymentTxs {
		if ex.RazorpayPaymentID == tx.RazorpayPaymentID {
			return nil, ErrConflict
		}
	}
	m.paymentTxs[tx.ID] = tx
	return &tx, nil
}

func (m *MemStore) GetPaymentTransactionByID(_ context.Context, id string) (*domain.PaymentTransaction, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.paymentTxs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &t, nil
}

func (m *MemStore) GetPaymentTransactionByOrderID(_ context.Context, orderID string) (*domain.PaymentTransaction, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, t := range m.paymentTxs {
		if t.OrderID == orderID {
			return &t, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemStore) ListStudentPayments(_ context.Context, studentID string) ([]PaymentDetail, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.listPaymentsFiltered(studentID), nil
}

func (m *MemStore) ListAllPayments(_ context.Context) ([]PaymentDetail, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.listPaymentsFiltered(""), nil
}

func (m *MemStore) ListAllPaymentsPaged(_ context.Context, limit, offset int) ([]PaymentDetail, int, error) {
	limit, offset = ClampPage(limit, offset)
	m.mu.RLock()
	defer m.mu.RUnlock()
	all := m.listPaymentsFiltered("")
	total := len(all)
	if offset >= total {
		return []PaymentDetail{}, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return all[offset:end], total, nil
}

func (m *MemStore) listPaymentsFiltered(studentID string) []PaymentDetail {
	var out []PaymentDetail
	for _, o := range m.paymentOrders {
		if studentID != "" && o.StudentID != studentID {
			continue
		}
		pd := PaymentDetail{Order: o}
		if tr, ok := m.tracks[o.TrackID]; ok {
			pd.TrackTitle = tr.Title
			pd.TrackDomain = tr.Domain
		}
		if sp, ok := m.studentProfiles[o.StudentID]; ok {
			pd.StudentName = sp.FullName
		}
		if u, ok := m.users[o.StudentID]; ok {
			pd.StudentEmail = u.Email
		}
		if app, ok := m.applications[o.ApplicationID]; ok {
			pd.ApplicationStatus = string(app.Status)
		}
		for _, t := range m.paymentTxs {
			if t.OrderID == o.ID {
				txCopy := t
				pd.Transaction = &txCopy
				break
			}
		}
		var latestRR *domain.RefundRequest
		for _, rr := range m.refundRequests {
			if rr.OrderID == o.ID && (latestRR == nil || rr.CreatedAt.After(latestRR.CreatedAt)) {
				rrCopy := rr
				latestRR = &rrCopy
			}
		}
		if latestRR != nil {
			pd.RefundRequest = latestRR
			for _, rt := range m.refundTxs {
				if rt.RefundRequestID == latestRR.ID {
					rtCopy := rt
					pd.RefundTransaction = &rtCopy
					break
				}
			}
		}
		for _, pc := range m.paymentComplaints {
			if pc.OrderID != nil && *pc.OrderID == o.ID {
				pd.ComplaintsCount++
			}
		}
		out = append(out, pd)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Order.CreatedAt.After(out[j].Order.CreatedAt) })
	return out
}

func (m *MemStore) RecordWebhookEventIfNew(_ context.Context, eventID, _, _, _ string, _ map[string]any, _ bool) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if processed, exists := m.webhookEvents[eventID]; exists && processed {
		return false, nil
	}
	m.webhookEvents[eventID] = true
	return true, nil
}

func (m *MemStore) MarkWebhookEventProcessed(_ context.Context, eventID string, processed bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.webhookEvents[eventID]; !ok {
		return ErrNotFound
	}
	m.webhookEvents[eventID] = processed
	return nil
}

func (m *MemStore) CreateRefundRequest(_ context.Context, req domain.RefundRequest) (*domain.RefundRequest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, existing := range m.refundRequests {
		if existing.TransactionID == req.TransactionID &&
			(existing.Status == "PENDING" || existing.Status == "APPROVED" ||
				existing.Status == "PROCESSING" || existing.Status == "PROCESSED") {
			return nil, ErrConflict
		}
	}
	m.refundRequests[req.ID] = req
	return &req, nil
}

func (m *MemStore) GetRefundRequestByID(_ context.Context, id string) (*domain.RefundRequest, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.refundRequests[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &r, nil
}

func (m *MemStore) GetRefundRequestByRazorpayID(_ context.Context, refundID string) (*domain.RefundRequest, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, tx := range m.refundTxs {
		if tx.RazorpayRefundID == refundID {
			r, ok := m.refundRequests[tx.RefundRequestID]
			if !ok {
				return nil, ErrNotFound
			}
			return &r, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemStore) ClaimRefundRequest(_ context.Context, id, reviewedBy, reviewReason string) (*domain.RefundRequest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.refundRequests[id]
	if !ok {
		return nil, ErrNotFound
	}
	if r.Status != "PENDING" {
		return nil, ErrConflict
	}
	now := time.Now().UTC()
	r.Status = "PROCESSING"
	r.ReviewedBy = reviewedBy
	r.ReviewReason = reviewReason
	r.ReviewedAt = &now
	m.refundRequests[id] = r
	return &r, nil
}

func (m *MemStore) ListRefundRequests(_ context.Context, studentID string) ([]domain.RefundRequest, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.RefundRequest
	for _, r := range m.refundRequests {
		if studentID == "" || r.StudentID == studentID {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (m *MemStore) UpdateRefundRequestStatus(_ context.Context, id, status, reviewedBy, reviewReason string, tx *domain.RefundTransaction) (*domain.RefundRequest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.refundRequests[id]
	if !ok {
		return nil, ErrNotFound
	}
	now := time.Now().UTC()
	r.Status = status
	r.ReviewedBy = reviewedBy
	r.ReviewReason = reviewReason
	r.ReviewedAt = &now
	m.refundRequests[id] = r
	if tx != nil {
		m.refundTxs[tx.ID] = *tx
	}
	return &r, nil
}

func (m *MemStore) UpdateRefundTransactionStatus(_ context.Context, refundID, status string, processedAt *time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, tx := range m.refundTxs {
		if tx.RazorpayRefundID == refundID {
			tx.Status = status
			tx.ProcessedAt = processedAt
			m.refundTxs[id] = tx
			return nil
		}
	}
	return ErrNotFound
}

func (m *MemStore) hydrateComplaint(c *domain.PaymentComplaint) {
	if sp, ok := m.studentProfiles[c.StudentID]; ok {
		c.StudentName = sp.FullName
	}
	if u, ok := m.users[c.StudentID]; ok {
		c.StudentEmail = u.Email
	}
	if c.OrderID != nil {
		if o, ok := m.paymentOrders[*c.OrderID]; ok {
			c.RazorpayOrderID = o.RazorpayOrderID
			c.ReceiptNumber = o.ReceiptNumber
			if tr, ok := m.tracks[o.TrackID]; ok {
				c.TrackTitle = tr.Title
			}
		}
	}
}

func (m *MemStore) CreatePaymentComplaint(_ context.Context, c domain.PaymentComplaint) (*domain.PaymentComplaint, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.hydrateComplaint(&c)
	m.paymentComplaints[c.ID] = c
	return &c, nil
}

func (m *MemStore) GetPaymentComplaintByID(_ context.Context, id string) (*domain.PaymentComplaint, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, ok := m.paymentComplaints[id]
	if !ok {
		return nil, ErrNotFound
	}
	m.hydrateComplaint(&c)
	return &c, nil
}

func (m *MemStore) ListPaymentComplaints(_ context.Context, studentID, status string) ([]domain.PaymentComplaint, error) {
	items, _, err := m.ListPaymentComplaintsPaged(context.Background(), studentID, status, 50, 0)
	return items, err
}

func (m *MemStore) ListPaymentComplaintsPaged(_ context.Context, studentID, status string, limit, offset int) ([]domain.PaymentComplaint, int, error) {
	limit, offset = ClampPage(limit, offset)
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.PaymentComplaint
	for _, c := range m.paymentComplaints {
		if studentID != "" && c.StudentID != studentID {
			continue
		}
		if status != "" && c.Status != status {
			continue
		}
		m.hydrateComplaint(&c)
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	total := len(out)
	if offset >= total {
		return []domain.PaymentComplaint{}, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return out[offset:end], total, nil
}

func (m *MemStore) UpdatePaymentComplaint(_ context.Context, id, status, adminNotes, resolutionSummary, handledBy string) (*domain.PaymentComplaint, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.paymentComplaints[id]
	if !ok {
		return nil, ErrNotFound
	}
	now := time.Now().UTC()
	c.Status = status
	c.AdminNotes = adminNotes
	c.ResolutionSummary = resolutionSummary
	c.HandledBy = handledBy
	if status == "RESOLVED" || status == "CLOSED" || status == "REJECTED" {
		c.ResolvedAt = &now
	} else {
		c.ResolvedAt = nil
	}
	c.UpdatedAt = now
	m.paymentComplaints[id] = c
	m.hydrateComplaint(&c)
	return &c, nil
}

func (m *MemStore) GetCertificateConfig(_ context.Context, trackID *string) (*domain.CertificateConfig, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if trackID != nil && *trackID != "" {
		if cfg, ok := m.certConfigs[*trackID]; ok {
			return &cfg, nil
		}
	}
	cfg := m.certConfigs["GLOBAL"]
	return &cfg, nil
}

func (m *MemStore) UpsertCertificateConfig(_ context.Context, cfg domain.CertificateConfig) (*domain.CertificateConfig, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := "GLOBAL"
	if cfg.TrackID != nil && *cfg.TrackID != "" {
		key = *cfg.TrackID
	}
	cfg.UpdatedAt = time.Now().UTC()
	m.certConfigs[key] = cfg
	return &cfg, nil
}

func (m *MemStore) CreateCertificate(_ context.Context, cert domain.Certificate, _ string) (*domain.Certificate, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.certsByCID[cert.CID]; exists {
		return nil, ErrConflict
	}
	m.certificates[cert.ID] = cert
	m.certsByCID[cert.CID] = cert.ID
	return &cert, nil
}

func (m *MemStore) GetCertificateByCID(_ context.Context, cid string) (*domain.Certificate, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	id, ok := m.certsByCID[cid]
	if !ok {
		return nil, ErrNotFound
	}
	c := m.certificates[id]
	return &c, nil
}

func (m *MemStore) GetCertificateByID(_ context.Context, id string) (*domain.Certificate, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, ok := m.certificates[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &c, nil
}

func (m *MemStore) ListStudentCertificates(_ context.Context, studentID string) ([]domain.Certificate, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.Certificate
	for _, c := range m.certificates {
		if c.StudentID == studentID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (m *MemStore) ListAllCertificates(_ context.Context) ([]domain.Certificate, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.Certificate
	for _, c := range m.certificates {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].IssuedAt.After(out[j].IssuedAt) })
	return out, nil
}

func (m *MemStore) RevokeCertificate(_ context.Context, certID, _, reason string) (*domain.Certificate, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.certificates[certID]
	if !ok {
		return nil, ErrNotFound
	}
	c.Status = domain.CertRevoked
	m.certificates[certID] = c
	m.certRevocations[certID] = struct {
		reason string
		at     time.Time
	}{reason: reason, at: time.Now().UTC()}
	return &c, nil
}

func (m *MemStore) SupersedeCertificate(_ context.Context, oldCertID, newCertID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.certificates[oldCertID]
	if !ok {
		return ErrNotFound
	}
	c.Status = domain.CertSuperseded
	c.SupersededByID = &newCertID
	m.certificates[oldCertID] = c
	return nil
}

func (m *MemStore) GetLatestRevocation(_ context.Context, certID string) (string, *time.Time, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rev, ok := m.certRevocations[certID]
	if !ok {
		return "", nil, nil
	}
	return rev.reason, &rev.at, nil
}

func (m *MemStore) LogCertificateVerification(_ context.Context, _ string, _ *string, _ domain.CertificateStatus, _, _ string) error {
	return nil
}

func (m *MemStore) ListActivePolicies(_ context.Context) ([]domain.PolicyVersion, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.PolicyVersion
	for _, p := range m.policies {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PolicyType < out[j].PolicyType })
	return out, nil
}

func (m *MemStore) UpsertPolicyVersion(_ context.Context, pv domain.PolicyVersion, _ string) (*domain.PolicyVersion, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	pv.EffectiveFrom = time.Now().UTC()
	pv.IsActive = true
	m.policies[pv.PolicyType] = pv
	return &pv, nil
}

func (m *MemStore) RecordConsent(_ context.Context, c domain.UserConsent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.consents = append(m.consents, c)
	return nil
}

func (m *MemStore) CreateDataAccessRequest(_ context.Context, req domain.DataAccessRequest) (*domain.DataAccessRequest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dataRequests[req.ID] = req
	return &req, nil
}

func (m *MemStore) ListDataAccessRequests(_ context.Context, userID string) ([]domain.DataAccessRequest, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.DataAccessRequest
	for _, r := range m.dataRequests {
		if userID == "" || r.UserID == userID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *MemStore) UpdateDataAccessRequest(_ context.Context, id, status, notes, handledBy string) (*domain.DataAccessRequest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.dataRequests[id]
	if !ok {
		return nil, ErrNotFound
	}
	now := time.Now().UTC()
	r.Status = status
	r.AdminNotes = notes
	r.HandledBy = handledBy
	r.HandledAt = &now
	m.dataRequests[id] = r
	return &r, nil
}

func (m *MemStore) AppendAuditLog(_ context.Context, entry domain.AuditLog) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.auditLogs = append(m.auditLogs, entry)
	return nil
}

func (m *MemStore) ListAuditLogs(ctx context.Context, limit int) ([]domain.AuditLog, error) {
	items, _, err := m.ListAuditLogsPaged(ctx, limit, 0)
	return items, err
}

func (m *MemStore) ListAuditLogsPaged(_ context.Context, limit, offset int) ([]domain.AuditLog, int, error) {
	limit, offset = ClampPage(limit, offset)
	m.mu.RLock()
	defer m.mu.RUnlock()
	total := len(m.auditLogs)
	if offset >= total {
		return []domain.AuditLog{}, total, nil
	}
	out := make([]domain.AuditLog, 0, limit)
	startIdx := total - 1 - offset
	for i := startIdx; i >= 0 && len(out) < limit; i-- {
		out = append(out, m.auditLogs[i])
	}
	return out, total, nil
}

func (m *MemStore) ListCMSContents(_ context.Context) ([]domain.CMSContent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []domain.CMSContent
	for _, c := range m.cmsContents {
		out = append(out, c)
	}
	return out, nil
}

func (m *MemStore) UpsertCMSContent(_ context.Context, cms domain.CMSContent, _ string) (*domain.CMSContent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cms.UpdatedAt = time.Now().UTC()
	m.cmsContents[cms.SectionKey] = cms
	return &cms, nil
}

func (m *MemStore) CreateContactEnquiry(_ context.Context, eq domain.ContactEnquiry) (*domain.ContactEnquiry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.enquiries = append(m.enquiries, eq)
	return &eq, nil
}

func (m *MemStore) ListContactEnquiries(_ context.Context) ([]domain.ContactEnquiry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]domain.ContactEnquiry(nil), m.enquiries...), nil
}

func (m *MemStore) SaveFileMetadata(_ context.Context, storageKey, ownerID, category, origName, mimeType string, size int64, _ string, isPrivate bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fileMetadata[storageKey] = FileMeta{
		StorageKey: storageKey, OwnerID: ownerID, Category: category,
		OriginalFilename: origName, MimeType: mimeType, FileSizeBytes: size, IsPrivate: isPrivate,
	}
	return nil
}

func (m *MemStore) GetFileMetadata(_ context.Context, storageKey string) (*FileMeta, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	fm, ok := m.fileMetadata[storageKey]
	if !ok {
		return nil, ErrNotFound
	}
	return &fm, nil
}

func (m *MemStore) GetAdminAnalytics(_ context.Context) (*AdminAnalytics, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var a AdminAnalytics
	for _, u := range m.users {
		if u.Role == domain.RoleStudent {
			a.TotalStudents++
			if u.AccountStatus == domain.AccountActive {
				a.ActiveStudents++
			}
		}
	}
	for _, t := range m.tracks {
		a.TotalTracks++
		if t.Status == domain.TrackPublished {
			a.PublishedTracks++
		}
	}
	for _, app := range m.applications {
		switch app.Status {
		case domain.AppAccepted:
			a.AcceptedApplications++
		case domain.AppRejected:
			a.RejectedApplications++
		case domain.AppSubmitted, domain.AppPaymentPending, domain.AppPaymentSuccessful, domain.AppUnderReview:
			a.PendingApplications++
		}
	}
	for _, tx := range m.paymentTxs {
		if tx.Status == domain.PayCaptured {
			a.TotalRevenuePaise += tx.AmountPaise
		}
	}
	for _, ord := range m.paymentOrders {
		if ord.Status == domain.PayCreated || ord.Status == domain.PayPending {
			a.PendingPayments++
		}
	}
	a.RefundsCount = len(m.refundTxs)
	for _, sub := range m.submissions {
		if sub.IsLatest && (sub.Status == domain.SubSubmitted || sub.Status == domain.SubResubmitted || sub.Status == domain.SubUnderEvaluation) {
			a.PendingEvaluations++
		}
	}
	for _, c := range m.certificates {
		if c.Status == domain.CertValid {
			a.CertificatesIssued++
		} else if c.Status == domain.CertRevoked {
			a.CertificatesRevoked++
		}
	}
	return &a, nil
}
