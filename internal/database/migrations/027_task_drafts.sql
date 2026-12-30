ALTER TABLE calendar_events ADD COLUMN all_day BOOLEAN NOT NULL DEFAULT FALSE;
CREATE TABLE telegram_task_drafts (
 chat_id BIGINT PRIMARY KEY, message_id BIGINT NOT NULL, title TEXT NOT NULL,
 event_at TIMESTAMPTZ NOT NULL, reminder_at TIMESTAMPTZ, all_day BOOLEAN NOT NULL
);
