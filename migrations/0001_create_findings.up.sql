CREATE TABLE IF NOT EXISTS findings (
    id            TEXT PRIMARY KEY,
    title         TEXT NOT NULL,
    package_name  TEXT NOT NULL,
    severity      TEXT NOT NULL CHECK (severity IN ('critical', 'high', 'medium', 'low', 'info')),
    status        TEXT NOT NULL CHECK (status IN ('open', 'resolved')),
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_findings_severity_status
    ON findings (severity, status);
