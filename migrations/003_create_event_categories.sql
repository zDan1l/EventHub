CREATE TABLE IF NOT EXISTS event_categories (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(100) NOT NULL,
    slug       VARCHAR(120) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);
 
INSERT INTO event_categories (name, slug) VALUES
    ('Seminar', 'seminar'), ('Workshop', 'workshop'), ('Lomba', 'lomba')
ON CONFLICT (slug) DO NOTHING;
 
ALTER TABLE events ADD COLUMN IF NOT EXISTS category_id BIGINT REFERENCES event_categories(id);
ALTER TABLE events ADD COLUMN IF NOT EXISTS created_by  BIGINT REFERENCES users(id);
CREATE INDEX IF NOT EXISTS idx_events_category ON events (category_id);
