-- Migration 000004: Payment Complaints & Dispute Tracking

CREATE TABLE IF NOT EXISTS payment_complaints (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    complaint_ref VARCHAR(40) NOT NULL UNIQUE,
    student_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    order_id UUID NULL REFERENCES payment_orders(id) ON DELETE RESTRICT,
    transaction_id UUID NULL REFERENCES payment_transactions(id) ON DELETE RESTRICT,
    category VARCHAR(50) NOT NULL
        CHECK (category IN (
            'PAYMENT_DEBITED_NOT_UPDATED',
            'DUPLICATE_CHARGE',
            'REFUND_NOT_RECEIVED',
            'RECEIPT_DISCREPANCY',
            'CHECKOUT_FAILURE',
            'FEE_OR_EXEMPTION_ISSUE',
            'OTHER'
        )),
    subject VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    gateway_reference VARCHAR(120) NOT NULL DEFAULT '',
    amount_disputed_paise BIGINT NOT NULL DEFAULT 0 CHECK (amount_disputed_paise >= 0),
    status VARCHAR(30) NOT NULL DEFAULT 'OPEN'
        CHECK (status IN ('OPEN', 'UNDER_REVIEW', 'RESOLVED', 'CLOSED', 'REJECTED')),
    admin_notes TEXT NOT NULL DEFAULT '',
    resolution_summary TEXT NOT NULL DEFAULT '',
    handled_by UUID NULL REFERENCES users(id) ON DELETE RESTRICT,
    resolved_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payment_complaints_student ON payment_complaints (student_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_payment_complaints_status ON payment_complaints (status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_payment_complaints_order ON payment_complaints (order_id) WHERE order_id IS NOT NULL;
