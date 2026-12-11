-- Paid probes reserve balance before contacting providers. Settlement and
-- refunds are durable and idempotent, separate from replaceable scan snapshots.
CREATE TABLE IF NOT EXISTS health_probe_payments (
    id UUID PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    group_id BIGINT NOT NULL,
    request_fingerprint TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'reserved' CHECK (status IN ('reserved','completed','failed')),
    reserved NUMERIC(20,8) NOT NULL CHECK (reserved > 0),
    cost NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (cost >= 0),
    fee NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (fee >= 0),
    charged NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (charged >= 0 AND charged <= reserved),
    result JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS health_probe_payments_user_created ON health_probe_payments(user_id,created_at DESC);
CREATE INDEX IF NOT EXISTS health_probe_payments_unsettled ON health_probe_payments(created_at) WHERE status='reserved';
