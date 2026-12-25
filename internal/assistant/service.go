package assistant

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"homework-reminder-bot/internal/config"
	"homework-reminder-bot/internal/repository/postgres"
)

var (
	ErrInvalid  = errors.New("invalid assistant request")
	ErrConflict = errors.New("schedule or task state changed")
	ErrMissing  = errors.New("item not found")
)

type Service struct {
	db       *sql.DB
	cfg      config.Config
	provider AIProvider
	search   Retriever
	now      func() time.Time
}

func New(db *sql.DB, cfg config.Config, provider AIProvider) *Service {
	return &Service{db: db, cfg: cfg, provider: provider, now: time.Now, search: postgresSearch{db}}
}

func (s *Service) SetRetriever(search Retriever) { s.search = search }

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func (s *Service) begin(ctx context.Context, user int64) (*sql.Tx, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", user); err != nil {
		tx.Rollback()
		return nil, err
	}
	return tx, nil
}

func enqueue(ctx context.Context, tx *sql.Tx, user int64) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO assistant_jobs(chat_id,due) VALUES($1,now())
 ON CONFLICT(chat_id) DO UPDATE SET due=now(),revision=assistant_jobs.revision+1,attempts=0`, user)
	return err
}

type Work struct {
	Task    int64  `json:"task"`
	Action  string `json:"action"`
	Minutes int    `json:"minutes"`
	Key     string `json:"key"`
}

func (s *Service) Work(ctx context.Context, user int64, w Work) error {
	if w.Task < 1 || len(strings.TrimSpace(w.Key)) < 1 || len(w.Key) > 96 || (w.Action == "manual" && (w.Minutes < 1 || w.Minutes > 43200)) || (w.Action != "manual" && w.Minutes != 0) {
		return ErrInvalid
	}
	tx, err := s.begin(ctx, user)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	payload := fmt.Sprintf("%d:%s:%d", w.Task, w.Action, w.Minutes)
	var stored string
	err = tx.QueryRowContext(ctx, `INSERT INTO assistant_requests(chat_id,request_key,payload) VALUES($1,$2,$3)
 ON CONFLICT DO NOTHING RETURNING payload`, user, w.Key, payload).Scan(&stored)
	if err == sql.ErrNoRows {
		if err = tx.QueryRowContext(ctx, "SELECT payload FROM assistant_requests WHERE chat_id=$1 AND request_key=$2", user, w.Key).Scan(&stored); err != nil {
			return err
		}
		if stored != payload {
			return ErrConflict
		}
		return tx.Commit()
	}
	if err != nil {
		return err
	}
	var homework, event *int64
	var completed, blocked bool
	err = tx.QueryRowContext(ctx, `SELECT homework_id,event_id,completed,EXISTS(SELECT 1 FROM assistant_dependencies d
 JOIN assistant_schedule p ON p.id=d.prerequisite AND p.chat_id=d.chat_id WHERE d.task_id=a.id AND NOT p.completed)
 FROM assistant_schedule a WHERE chat_id=$1 AND id=$2`, user, w.Task).Scan(&homework, &event, &completed, &blocked)
	if err == sql.ErrNoRows {
		return ErrMissing
	}
	if err != nil {
		return err
	}
	if (completed && w.Action != "manual") || (blocked && w.Action != "pause" && w.Action != "manual") {
		return ErrConflict
	}
	switch w.Action {
	case "start", "resume":
		var running, worked bool
		err = tx.QueryRowContext(ctx, `SELECT COALESCE(bool_or(stopped IS NULL),false),COALESCE(bool_or(task_id=$2 AND manual_minutes IS NULL),false)
 FROM assistant_sessions WHERE chat_id=$1`, user, w.Task).Scan(&running, &worked)
		if err != nil {
			return err
		}
		if running || (w.Action == "resume") != worked {
			return ErrConflict
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO assistant_sessions(chat_id,task_id) VALUES($1,$2)", user, w.Task)
	case "pause":
		var result sql.Result
		result, err = tx.ExecContext(ctx, "UPDATE assistant_sessions SET stopped=clock_timestamp() WHERE chat_id=$1 AND task_id=$2 AND stopped IS NULL", user, w.Task)
		if err == nil {
			n, e := result.RowsAffected()
			if e != nil {
				return e
			}
			if n != 1 {
				return ErrConflict
			}
		}
	case "manual":
		var result sql.Result
		result, err = tx.ExecContext(ctx, `INSERT INTO assistant_sessions(chat_id,task_id,started,stopped,manual_minutes)
 SELECT $1,$2,now(),now(),$3 WHERE NOT EXISTS(SELECT 1 FROM assistant_sessions WHERE chat_id=$1 AND task_id=$2 AND stopped IS NULL)`, user, w.Task, w.Minutes)
		if err == nil {
			n, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if n == 0 {
				return ErrConflict
			}
		}
	case "finish":
		if homework != nil {
			err = postgres.SetHomeworkCompleted(ctx, tx, user, *homework, true, s.cfg.Timezone)
		} else {
			_, err = tx.ExecContext(ctx, "UPDATE calendar_events SET is_completed=true, completed_at=now(),completed_deadline=event_at WHERE chat_id=$1 AND id=$2", user, *event)
		}
	default:
		return ErrInvalid
	}
	if err != nil {
		return err
	}
	if w.Action != "finish" {
		if err = enqueue(ctx, tx, user); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type Metadata struct {
	Task       int64   `json:"task"`
	Category   string  `json:"category"`
	Minutes    int     `json:"minutes"`
	Complexity int     `json:"complexity"`
	Fixed      bool    `json:"fixed"`
	Splittable bool    `json:"splittable"`
	Depends    []int64 `json:"depends"`
}

func (s *Service) SetTask(ctx context.Context, user int64, m Metadata) error {
	m.Category = strings.TrimSpace(m.Category)
	if m.Task < 1 || len(m.Category) > 200 || m.Minutes < 0 || m.Minutes > 43200 || m.Complexity < 0 || m.Complexity > 5 || len(m.Depends) > 20 {
		return ErrInvalid
	}
	tx, err := s.begin(ctx, user)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var fixedPossible bool
	err = tx.QueryRowContext(ctx, "SELECT event_id IS NOT NULL AND NOT date_only FROM assistant_schedule WHERE chat_id=$1 AND id=$2 AND NOT completed", user, m.Task).Scan(&fixedPossible)
	if err == sql.ErrNoRows {
		return ErrMissing
	}
	if err != nil {
		return err
	}
	if m.Fixed && !fixedPossible {
		return ErrInvalid
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM assistant_dependencies WHERE chat_id=$1 AND task_id=$2", user, m.Task); err != nil {
		return err
	}
	seen := map[int64]bool{}
	for _, id := range m.Depends {
		if id < 1 || seen[id] {
			return ErrInvalid
		}
		seen[id] = true
		var valid bool
		err = tx.QueryRowContext(ctx, `WITH RECURSIVE chain(id) AS (SELECT $3::bigint UNION SELECT d.prerequisite FROM assistant_dependencies d JOIN chain c ON d.task_id=c.id WHERE d.chat_id=$1)
 SELECT EXISTS(SELECT 1 FROM assistant_tasks WHERE chat_id=$1 AND id=$3) AND NOT EXISTS(SELECT 1 FROM chain WHERE id=$2)`, user, m.Task, id).Scan(&valid)
		if err != nil {
			return err
		}
		if !valid {
			return ErrInvalid
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO assistant_dependencies VALUES($1,$2,$3)", user, m.Task, id); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `UPDATE assistant_tasks SET category=$3,baseline=$4, estimate=$4, complexity=$5, fixed=$6, splittable=$7,
 confidence=CASE WHEN $4>0 THEN 1 ELSE 0 END,assessed=$4>0, stages='[]' WHERE chat_id=$1 AND id=$2`, user, m.Task, m.Category, m.Minutes, m.Complexity, m.Fixed, m.Splittable)
	if err != nil {
		return err
	}
	if err = enqueue(ctx, tx, user); err != nil {
		return err
	}
	return tx.Commit()
}

type Task struct {
	ID         int64     `json:"id"`
	Title      string    `json:"title"`
	Category   string    `json:"category"`
	Priority   string    `json:"priority"`
	Deadline   time.Time `json:"deadline"`
	Fixed      bool      `json:"fixed"`
	Splittable bool      `json:"splittable"`
	Complexity int       `json:"complexity"`
	Estimate   int       `json:"estimate"`
	Baseline   int       `json:"baseline"`
	Actual     int       `json:"actual"`
	Remaining  int       `json:"remaining"`
	Confidence float64   `json:"confidence"`
	Completed  bool      `json:"completed"`
	Running    bool      `json:"running"`
	Started    bool      `json:"started"`
	Depends    []int64   `json:"depends"`
	Stages     []string  `json:"stages"`
	Blocked    bool      `json:"blocked"`
	CanFix     bool      `json:"can_fix"`
	Assessed   bool      `json:"-"`
}

func (s *Service) tasks(ctx context.Context, q queryer, user int64, now time.Time) ([]Task, error) {
	rows, err := q.QueryContext(ctx, `SELECT t.id,t.title,t.category,t.priority,t.deadline,t.date_only,t.fixed,t.splittable,t.complexity,t.estimate,t.baseline,
 COALESCE(a.seconds,0),t.confidence,t.completed,COALESCE(a.running,false),a.first_start IS NOT NULL,t.stages,t.assessed,t.event_id IS NOT NULL,
 COALESCE((SELECT json_agg(prerequisite) FROM assistant_dependencies WHERE chat_id=t.chat_id AND task_id=t.id),'[]'),
 EXISTS(SELECT 1 FROM assistant_dependencies d JOIN assistant_schedule p ON p.id=d.prerequisite AND p.chat_id=d.chat_id WHERE d.task_id=t.id AND NOT p.completed)
 FROM assistant_schedule t LEFT JOIN assistant_actual a ON t.id=a.task_id AND t.chat_id=a.chat_id
 WHERE t.chat_id=$1 AND (NOT t.completed OR t.completed_at>=$2) ORDER BY t.completed,t.deadline,t.id`, user, now.AddDate(0, 0, -30))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []Task
	for rows.Next() {
		var t Task
		var seconds int64
		var only, event bool
		var stages, depends []byte
		if err = rows.Scan(&t.ID, &t.Title, &t.Category, &t.Priority, &t.Deadline, &only, &t.Fixed, &t.Splittable, &t.Complexity, &t.Estimate, &t.Baseline, &seconds, &t.Confidence, &t.Completed, &t.Running, &t.Started, &stages, &t.Assessed, &event, &depends, &t.Blocked); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(stages, &t.Stages); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(depends, &t.Depends); err != nil {
			return nil, err
		}
		t.Deadline = t.Deadline.In(s.cfg.Timezone)
		if t.Fixed && t.Estimate == 0 {
			t.Estimate = 60
		}
		t.CanFix = event && !only
		if only {
			t.Deadline = midnight(t.Deadline).AddDate(0, 0, 1)
		}
		t.Actual = int((seconds + 30) / 60)
		if !t.Completed {
			t.Remaining = max(0, t.Estimate-t.Actual)
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}
