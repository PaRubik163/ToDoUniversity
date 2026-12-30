CREATE TABLE calendar_schedules (
    id BIGSERIAL PRIMARY KEY,
    chat_id BIGINT NOT NULL,
    title TEXT NOT NULL,
    start_month DATE NOT NULL,
    schedule JSONB NOT NULL CHECK (jsonb_typeof(schedule) = 'array'),
    reminder_minutes SMALLINT CHECK (reminder_minutes BETWEEN 0 AND 10080),
    generated_through DATE NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX calendar_schedules_active_idx ON calendar_schedules (generated_through) WHERE active;
CREATE INDEX calendar_schedules_user_idx ON calendar_schedules (chat_id);

ALTER TABLE calendar_events ADD COLUMN schedule_id BIGINT REFERENCES calendar_schedules(id) ON DELETE SET NULL;
ALTER TABLE calendar_events ADD COLUMN scheduled_for TIMESTAMPTZ;
-- Keep the original occurrence key when an individual event is moved.
CREATE UNIQUE INDEX calendar_events_schedule_occurrence_idx ON calendar_events (schedule_id, scheduled_for)
    WHERE schedule_id IS NOT NULL;
