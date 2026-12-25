-- The two existing sources keep their own deadlines and recurrence rules.
CREATE TABLE assistant_tasks (
    id BIGSERIAL PRIMARY KEY,
    chat_id BIGINT NOT NULL,
    homework_id BIGINT UNIQUE REFERENCES homework(id) ON DELETE CASCADE,
    event_id BIGINT UNIQUE REFERENCES calendar_events(id) ON DELETE CASCADE,
    category TEXT NOT NULL DEFAULT '',
    baseline INTEGER NOT NULL DEFAULT 0 CHECK (baseline BETWEEN 0 AND 43200),
    estimate INTEGER NOT NULL DEFAULT 0 CHECK (estimate BETWEEN 0 AND 43200),
    complexity INTEGER NOT NULL DEFAULT 0 CHECK (complexity BETWEEN 0 AND 5),
    confidence REAL NOT NULL DEFAULT 0 CHECK (confidence BETWEEN 0 AND 1),
    splittable BOOLEAN NOT NULL DEFAULT true,
    fixed BOOLEAN NOT NULL DEFAULT false,
    stages JSONB NOT NULL DEFAULT '[]',
    moves INTEGER NOT NULL DEFAULT 0,
    assessed BOOLEAN NOT NULL DEFAULT false,
    UNIQUE (chat_id,id),
    CHECK (num_nonnulls(homework_id,event_id)=1)
);
INSERT INTO assistant_tasks(chat_id,homework_id,category)
SELECT chat_id,id,subject FROM homework;
INSERT INTO assistant_tasks(chat_id,event_id,fixed)
SELECT chat_id,id,NOT all_day FROM calendar_events;

CREATE TABLE assistant_dependencies (
    chat_id BIGINT NOT NULL,
    task_id BIGINT NOT NULL,
    prerequisite BIGINT NOT NULL,
    PRIMARY KEY (task_id,prerequisite),
    CHECK (task_id<>prerequisite),
    FOREIGN KEY (chat_id,task_id) REFERENCES assistant_tasks(chat_id,id) ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED,
    FOREIGN KEY (chat_id,prerequisite) REFERENCES assistant_tasks(chat_id,id) ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED
);
CREATE TABLE assistant_sessions (
    id BIGSERIAL PRIMARY KEY,
    chat_id BIGINT NOT NULL,
    task_id BIGINT NOT NULL,
    started TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    stopped TIMESTAMPTZ,
    manual_minutes INTEGER CHECK (manual_minutes BETWEEN 1 AND 43200),
    CHECK (stopped IS NULL OR stopped>=started),
    CHECK (manual_minutes IS NULL OR stopped IS NOT NULL),
    FOREIGN KEY (chat_id,task_id) REFERENCES assistant_tasks(chat_id,id) ON DELETE CASCADE ON UPDATE CASCADE
);
CREATE UNIQUE INDEX one_active_session ON assistant_sessions(chat_id) WHERE stopped IS NULL;
CREATE INDEX assistant_session_task ON assistant_sessions(task_id);
CREATE TABLE assistant_requests (
    chat_id BIGINT NOT NULL,
    request_key TEXT NOT NULL,
    payload TEXT NOT NULL,
    PRIMARY KEY(chat_id,request_key)
);
CREATE TABLE assistant_settings (
    chat_id BIGINT PRIMARY KEY,
    preferences JSONB NOT NULL DEFAULT '{}',
    enabled BOOLEAN NOT NULL DEFAULT false,
    next_review TIMESTAMPTZ NOT NULL DEFAULT now(),
    next_week TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE assistant_memory (
    chat_id BIGINT NOT NULL,
    name TEXT NOT NULL,
    value TEXT NOT NULL,
    confirmed BOOLEAN NOT NULL DEFAULT false,
    observations INTEGER NOT NULL DEFAULT 0,
    confidence REAL NOT NULL DEFAULT 1,
    hidden BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY(chat_id,name)
);
CREATE TABLE assistant_jobs (
    chat_id BIGINT PRIMARY KEY,
    due TIMESTAMPTZ NOT NULL,
    revision BIGINT NOT NULL DEFAULT 1,
    locked_until TIMESTAMPTZ,
    attempts INTEGER NOT NULL DEFAULT 0,
    weekly BOOLEAN NOT NULL DEFAULT false
);
CREATE INDEX assistant_due ON assistant_jobs(due);
CREATE INDEX assistant_reviews ON assistant_settings(next_review);
CREATE INDEX assistant_weeks ON assistant_settings(next_week);
INSERT INTO assistant_settings(chat_id) SELECT DISTINCT chat_id FROM assistant_tasks;
CREATE TABLE assistant_recommendations (
    id BIGSERIAL PRIMARY KEY,
    chat_id BIGINT NOT NULL,
    task_id BIGINT NOT NULL,
    deadline TIMESTAMPTZ NOT NULL,
    starts TIMESTAMPTZ NOT NULL,
    ends TIMESTAMPTZ NOT NULL,
    explanation TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','accepted','rejected','chosen','expired')),
    reason TEXT NOT NULL DEFAULT '',
    created TIMESTAMPTZ NOT NULL DEFAULT now(),
    decided TIMESTAMPTZ,
    delivery TEXT NOT NULL DEFAULT 'pending',
    retry_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    attempts INTEGER NOT NULL DEFAULT 0,
    UNIQUE(task_id,deadline,starts,ends),
    FOREIGN KEY(chat_id,task_id) REFERENCES assistant_tasks(chat_id,id) ON DELETE CASCADE ON UPDATE CASCADE,
    CHECK(ends>starts AND ends<=deadline)
);
CREATE INDEX assistant_history ON assistant_recommendations(chat_id,id DESC);
CREATE TABLE assistant_blocks (
    id BIGSERIAL PRIMARY KEY,
    chat_id BIGINT NOT NULL,
    task_id BIGINT NOT NULL,
    recommendation_id BIGINT UNIQUE REFERENCES assistant_recommendations(id) ON DELETE CASCADE,
    starts TIMESTAMPTZ NOT NULL,
    ends TIMESTAMPTZ NOT NULL,
    CHECK(ends>starts),
    FOREIGN KEY(chat_id,task_id) REFERENCES assistant_tasks(chat_id,id) ON DELETE CASCADE ON UPDATE CASCADE
);
CREATE INDEX assistant_calendar ON assistant_blocks(chat_id,starts);
CREATE TABLE assistant_usage (
    day DATE NOT NULL,
    chat_id BIGINT NOT NULL,
    requests INTEGER NOT NULL DEFAULT 0,
    tokens BIGINT NOT NULL DEFAULT 0,
    reported BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY(day,chat_id)
);

CREATE VIEW assistant_schedule AS
SELECT a.*, h.title,h.priority,h.deadline,COALESCE(s.is_completed,false) AS completed,s.completed_at,
       true AS date_only
FROM assistant_tasks a JOIN homework h ON h.id=a.homework_id AND h.chat_id=a.chat_id
LEFT JOIN homework_status s ON s.homework_id=h.id
UNION ALL
SELECT a.*,e.title,e.priority,e.event_at,e.is_completed,e.completed_at,e.all_day
FROM assistant_tasks a JOIN calendar_events e ON e.id=a.event_id AND e.chat_id=a.chat_id;
CREATE VIEW assistant_actual AS
SELECT chat_id,task_id, sum(COALESCE(manual_minutes*60,extract(epoch FROM COALESCE(stopped,now())-started)))::bigint AS seconds,
       min(started) FILTER (WHERE manual_minutes IS NULL) AS first_start,
       bool_or(stopped IS NULL) AS running
FROM assistant_sessions GROUP BY chat_id,task_id;
CREATE INDEX assistant_homework_search ON homework USING gin(to_tsvector('simple',title));
CREATE INDEX assistant_event_search ON calendar_events USING gin(to_tsvector('simple',title));

-- Serialize schedule mutations, including writes through the old API and bot.
CREATE FUNCTION assistant_changed() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE owner_id bigint;
DECLARE target bigint;
DECLARE done boolean;
BEGIN
    IF TG_TABLE_NAME='homework_status' THEN
        SELECT chat_id,id INTO owner_id,target FROM assistant_tasks WHERE homework_id=NEW.homework_id;
        done := NEW.is_completed;
    ELSE
        owner_id := CASE WHEN TG_OP='DELETE' THEN OLD.chat_id ELSE NEW.chat_id END;
    END IF;
    IF owner_id IS NULL THEN RETURN NULL; END IF;
    PERFORM pg_advisory_xact_lock(owner_id);
    INSERT INTO assistant_settings(chat_id) VALUES(owner_id) ON CONFLICT DO NOTHING;
    IF TG_OP<>'DELETE' AND TG_TABLE_NAME='homework' THEN
        IF TG_OP='INSERT' THEN
            INSERT INTO assistant_tasks(chat_id,homework_id,category,baseline,estimate,complexity,confidence,splittable,stages,assessed)
            SELECT NEW.chat_id,NEW.id,COALESCE(p.category,NEW.subject),COALESCE(p.baseline,0),COALESCE(p.estimate,0),
                COALESCE(p.complexity,0),COALESCE(p.confidence,0),COALESCE(p.splittable,true),COALESCE(p.stages,'[]'),COALESCE(p.assessed,false)
            FROM (SELECT 1) seed LEFT JOIN assistant_tasks p ON p.homework_id=NEW.recurrence_source_id AND p.chat_id=NEW.chat_id;
        ELSE
            UPDATE assistant_tasks SET chat_id=NEW.chat_id, moves=moves+(OLD.deadline<>NEW.deadline)::int,
                category=CASE WHEN category=OLD.subject THEN NEW.subject ELSE category END,
                assessed=assessed AND (OLD.title=NEW.title OR confidence=1)
            WHERE homework_id=NEW.id;
        END IF;
    ELSIF TG_OP<>'DELETE' AND TG_TABLE_NAME='calendar_events' THEN
        IF TG_OP='INSERT' THEN
            INSERT INTO assistant_tasks(chat_id,event_id,fixed,category,baseline,estimate,complexity,confidence,assessed)
            SELECT NEW.chat_id,NEW.id,COALESCE(p.fixed,NOT NEW.all_day),COALESCE(p.category,''),COALESCE(p.baseline,0),
                COALESCE(p.estimate,0),COALESCE(p.complexity,0),COALESCE(p.confidence,0),COALESCE(p.assessed,false)
            FROM (SELECT 1) seed LEFT JOIN LATERAL (
                SELECT a.* FROM calendar_events e JOIN assistant_tasks a ON a.event_id=e.id
                WHERE e.chat_id=NEW.chat_id AND e.schedule_id=NEW.schedule_id AND e.id<>NEW.id ORDER BY e.id DESC LIMIT 1
            ) p ON true RETURNING id INTO target;
        ELSE
            UPDATE assistant_tasks SET chat_id=NEW.chat_id,moves=moves+(OLD.event_at<>NEW.event_at)::int,
                fixed=CASE WHEN OLD.all_day<>NEW.all_day THEN NOT NEW.all_day ELSE fixed END,
                assessed=assessed AND (OLD.title=NEW.title OR confidence=1)
            WHERE event_id=NEW.id RETURNING id INTO target;
        END IF;
        done := NEW.is_completed;
    END IF;
    IF done THEN
        UPDATE assistant_sessions SET stopped=clock_timestamp() WHERE task_id=target AND stopped IS NULL;
        DELETE FROM assistant_blocks WHERE task_id=target AND starts>=now();
        UPDATE assistant_recommendations SET status='expired' WHERE task_id=target AND status='pending';
    END IF;
    INSERT INTO assistant_jobs(chat_id,due) VALUES(owner_id,now())
    ON CONFLICT(chat_id) DO UPDATE SET due=now(),revision=assistant_jobs.revision+1,attempts=0;
    RETURN NULL;
END $$;
CREATE TRIGGER assistant_homework AFTER INSERT OR UPDATE OF deadline,title,subject,priority,chat_id OR DELETE ON homework
FOR EACH ROW EXECUTE FUNCTION assistant_changed();
CREATE TRIGGER assistant_events AFTER INSERT OR UPDATE OF event_at,title,priority,is_completed,chat_id OR DELETE ON calendar_events
FOR EACH ROW EXECUTE FUNCTION assistant_changed();
CREATE TRIGGER assistant_status AFTER INSERT OR UPDATE OF is_completed ON homework_status
FOR EACH ROW EXECUTE FUNCTION assistant_changed();
