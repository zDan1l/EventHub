CREATE TABLE IF NOT EXISTS registrations (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event_id    BIGINT      NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    ticket_code VARCHAR(20) NOT NULL UNIQUE,
    status      VARCHAR(20) NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending','approved','rejected','cancelled')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
 
-- Satu pendaftaran aktif per user per event.
CREATE UNIQUE INDEX IF NOT EXISTS uq_registration_active
    ON registrations (user_id, event_id)
    WHERE status IN ('pending','approved');
 
CREATE INDEX IF NOT EXISTS idx_registration_event_status
    ON registrations (event_id, status);
