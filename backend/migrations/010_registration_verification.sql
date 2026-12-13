CREATE TABLE IF NOT EXISTS pending_registrations (
    email TEXT PRIMARY KEY,
    company_data JSONB NOT NULL,
    user_data JSONB NOT NULL,
    code_hash TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_pending_registrations_expiry
    ON pending_registrations(expires_at);
