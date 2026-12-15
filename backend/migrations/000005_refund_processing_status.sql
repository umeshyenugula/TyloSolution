ALTER TABLE refund_requests
    DROP CONSTRAINT IF EXISTS refund_requests_status_check;

ALTER TABLE refund_requests
    ADD CONSTRAINT refund_requests_status_check
    CHECK (status IN ('PENDING', 'APPROVED', 'PROCESSING', 'REJECTED', 'PROCESSED', 'FAILED'));

ALTER TABLE refund_transactions
    ALTER COLUMN processed_at DROP NOT NULL;
