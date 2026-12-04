CREATE TABLE IF NOT EXISTS attendances (
    id              BIGSERIAL PRIMARY KEY,
    registration_id BIGINT      NOT NULL UNIQUE REFERENCES registrations(id) ON DELETE CASCADE,
    checked_in_by   BIGINT      REFERENCES users(id) ON DELETE SET NULL,
    checked_in_at   TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
