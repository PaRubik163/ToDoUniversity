CREATE TABLE study_suggestions (
    homework_id BIGINT NOT NULL REFERENCES homework(id) ON DELETE CASCADE,
    deadline TIMESTAMPTZ NOT NULL,
    chat_id BIGINT NOT NULL,
    suggestion_date DATE NOT NULL,
    locked_until TIMESTAMPTZ NOT NULL,
    sent_at TIMESTAMPTZ,
    PRIMARY KEY (chat_id, suggestion_date)
);

CREATE INDEX study_suggestions_sent_idx ON study_suggestions (homework_id, deadline)
    WHERE sent_at IS NOT NULL;
