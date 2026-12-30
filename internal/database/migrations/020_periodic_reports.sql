DROP TABLE IF EXISTS daily_recommendation_log;

CREATE TABLE report_scheduler (
    id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
    scheduled_through TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO report_scheduler (id) VALUES (TRUE);

CREATE TABLE statistics_report_log (
    chat_id BIGINT NOT NULL,
    period_kind TEXT NOT NULL CHECK (period_kind IN ('week', 'month')),
    period_start TIMESTAMPTZ NOT NULL,
    period_end TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent')),
    message TEXT,
    attempts INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    locked_until TIMESTAMPTZ,
    sent_at TIMESTAMPTZ,
    last_error TEXT,
    PRIMARY KEY (chat_id, period_kind, period_start)
);
CREATE INDEX statistics_report_pending_idx ON statistics_report_log (next_attempt_at) WHERE status = 'pending';

-- Preserve the deadline used when completing a task, even if it is later edited.
ALTER TABLE calendar_events ADD COLUMN completed_deadline TIMESTAMPTZ;
UPDATE calendar_events SET completed_deadline = event_at WHERE is_completed;
ALTER TABLE homework_status ADD COLUMN completed_deadline TIMESTAMPTZ;
UPDATE homework_status s SET completed_deadline = h.deadline FROM homework h WHERE h.id = s.homework_id AND s.is_completed;
