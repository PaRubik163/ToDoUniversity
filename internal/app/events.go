package app

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type calendarEvent struct {
	AllDay        bool   `json:"all_day,omitempty"`
	Priority      string `json:"priority"`
	ScheduleID    *int64 `json:"schedule_id,omitempty"`
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	EventAt       string `json:"event_at"`
	ReminderHours int    `json:"reminder_hours"`
	ReminderAt    string `json:"reminder_at"`
	Completed     bool   `json:"completed"`
	CompletedAt   string `json:"completed_at,omitempty"`
}

type calendarEventRequest struct {
	Priority   *string `json:"priority"`
	Title      string  `json:"title"`
	EventAt    string  `json:"event_at"`
	ReminderAt string  `json:"reminder_at"`
}

func calendarPriority(value *string) (string, error) {
	if value == nil {
		return "medium", nil
	}
	priority := strings.TrimSpace(*value)
	if priority != "low" && priority != "medium" && priority != "high" {
		return "", fmt.Errorf("priority must be low, medium or high")
	}
	return priority, nil
}

func (b *Bot) handleEvents(w http.ResponseWriter, r *http.Request, userID int64) {
	switch r.Method {
	case http.MethodGet:
		month := strings.TrimSpace(r.URL.Query().Get("month"))
		start, err := time.ParseInLocation("2006-01", month, b.config.Timezone)
		if err != nil || start.Format("2006-01") != month {
			http.Error(w, "month must be in YYYY-MM format", http.StatusBadRequest)
			return
		}
		rows, err := b.db.QueryContext(r.Context(), `SELECT id, title, event_at, reminder_at, is_completed, completed_at, schedule_id, priority, all_day FROM calendar_events WHERE chat_id = $1 AND event_at >= $2 AND event_at < $3 ORDER BY event_at, id`, userID, start, start.AddDate(0, 1, 0))
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		items := make([]calendarEvent, 0)
		for rows.Next() {
			var item calendarEvent
			var at time.Time
			var reminderAt *time.Time
			var completedAt *time.Time
			if err := rows.Scan(&item.ID, &item.Title, &at, &reminderAt, &item.Completed, &completedAt, &item.ScheduleID, &item.Priority, &item.AllDay); err != nil {
				http.Error(w, "database error", http.StatusInternalServerError)
				return
			}
			item.EventAt = at.In(b.config.Timezone).Format(time.RFC3339)
			if reminderAt != nil {
				item.ReminderAt = reminderAt.In(b.config.Timezone).Format(time.RFC3339)
			}
			if completedAt != nil {
				item.CompletedAt = completedAt.In(b.config.Timezone).Format(time.RFC3339)
			}
			items = append(items, item)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, items)
	case http.MethodPost:
		var req calendarEventRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		req.Title = strings.TrimSpace(req.Title)
		priority, priorityErr := calendarPriority(req.Priority)
		at, err := time.ParseInLocation("2006-01-02T15:04", strings.TrimSpace(req.EventAt), b.config.Timezone)
		reminderAt, reminderErr := parseEventReminder(req.ReminderAt, b.config.Timezone)
		if req.Title == "" || len(req.Title) > 300 || err != nil || reminderErr != nil || priorityErr != nil {
			http.Error(w, "title, event_at, reminder_at, or priority is invalid", http.StatusBadRequest)
			return
		}
		var id int64
		if err := b.db.QueryRowContext(r.Context(), `INSERT INTO calendar_events (chat_id, title, event_at, reminder_at, priority) VALUES ($1,$2,$3,$4,$5) RETURNING id`, userID, req.Title, at, reminderAt, priority).Scan(&id); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, calendarEvent{ID: id, Title: req.Title, Priority: priority, EventAt: at.Format(time.RFC3339), ReminderAt: formatEventReminder(reminderAt, b.config.Timezone)})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (b *Bot) saveEventChanges(w http.ResponseWriter, r *http.Request, userID, id int64) error {
	var req calendarEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return err
	}
	req.Title = strings.TrimSpace(req.Title)
	priority, priorityErr := calendarPriority(req.Priority)
	at, err := time.ParseInLocation("2006-01-02T15:04", strings.TrimSpace(req.EventAt), b.config.Timezone)
	reminderAt, reminderErr := parseEventReminder(req.ReminderAt, b.config.Timezone)
	if req.Title == "" || len(req.Title) > 300 || err != nil || reminderErr != nil || priorityErr != nil {
		http.Error(w, "title, event_at, reminder_at, or priority is invalid", http.StatusBadRequest)
		return fmt.Errorf("invalid event fields")
	}
	tx, err := b.db.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return err
	}
	defer tx.Rollback()
	var oldAt time.Time
	var oldReminder *time.Time
	var oldPriority string
	err = tx.QueryRowContext(r.Context(), `SELECT event_at,reminder_at,priority FROM calendar_events WHERE id=$1 AND chat_id=$2 FOR UPDATE`, id, userID).Scan(&oldAt, &oldReminder, &oldPriority)
	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return fmt.Errorf("event not found")
	}
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return err
	}
	if req.Priority == nil {
		priority = oldPriority
	}
	if _, err := tx.ExecContext(r.Context(), `UPDATE calendar_events SET all_day=all_day AND (event_at AT TIME ZONE $7)::time=($4::timestamptz AT TIME ZONE $7)::time,title=$3,event_at=$4,reminder_at=$5,priority=$6 WHERE id=$1 AND chat_id=$2`, id, userID, req.Title, at, reminderAt, priority, sqlTimezone(b.config.Timezone)); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return err
	}
	reminderChanged := (oldReminder == nil) != (reminderAt == nil) || (oldReminder != nil && reminderAt != nil && !oldReminder.Equal(*reminderAt))
	if !oldAt.Equal(at) || reminderChanged {
		if _, err := tx.ExecContext(r.Context(), `DELETE FROM calendar_event_reminder_log WHERE event_id=$1`, id); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return err
	}
	writeJSON(w, calendarEvent{ID: id, Title: req.Title, Priority: priority, EventAt: at.Format(time.RFC3339), ReminderAt: formatEventReminder(reminderAt, b.config.Timezone)})
	return nil
}

func sqlTimezone(loc *time.Location) string {
	if _, err := time.LoadLocation(loc.String()); err == nil {
		return loc.String()
	}
	// PostgreSQL interprets numeric zone strings with POSIX signs.
	_, offset := time.Now().In(loc).Zone()
	return time.Now().In(time.FixedZone("", -offset)).Format("-07:00")
}

func parseEventReminder(value string, timezone *time.Location) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	at, err := time.ParseInLocation("2006-01-02T15:04", value, timezone)
	if err != nil || at.Format("2006-01-02T15:04") != value {
		return nil, fmt.Errorf("invalid reminder_at")
	}
	return &at, nil
}

func formatEventReminder(value *time.Time, timezone *time.Location) string {
	if value == nil {
		return ""
	}
	return value.In(timezone).Format(time.RFC3339)
}

func (b *Bot) handleEventItem(w http.ResponseWriter, r *http.Request, userID int64) {
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/events/"), "/"), "/")
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || id < 1 {
		http.Error(w, "invalid event id", http.StatusBadRequest)
		return
	}
	switch {
	case r.Method == http.MethodPut && len(parts) == 2 && parts[1] == "reschedule":
		var req struct {
			EventAt string `json:"event_at"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		at, err := time.ParseInLocation("2006-01-02T15:04", req.EventAt, b.config.Timezone)
		if err != nil || at.Format("2006-01-02T15:04") != req.EventAt {
			http.Error(w, "invalid event_at", http.StatusBadRequest)
			return
		}
		tx, err := b.db.BeginTx(r.Context(), nil)
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()
		result, err := tx.ExecContext(r.Context(), `UPDATE calendar_events
			SET all_day=all_day AND (event_at AT TIME ZONE $4)::time=($3::timestamptz AT TIME ZONE $4)::time, reminder_at=reminder_at+($3::timestamptz-event_at), event_at=$3
			WHERE id=$1 AND chat_id=$2 AND NOT is_completed`, id, userID, at, sqlTimezone(b.config.Timezone))
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		if n, _ := result.RowsAffected(); n == 0 {
			http.Error(w, "open event not found", http.StatusNotFound)
			return
		}
		if _, err := tx.ExecContext(r.Context(), `DELETE FROM calendar_event_reminder_log WHERE event_id=$1`, id); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPut && len(parts) == 1:
		if err := b.saveEventChanges(w, r, userID, id); err != nil {
			return
		}
	case r.Method == http.MethodPut && len(parts) == 2 && parts[1] == "status":
		var req struct {
			Completed bool `json:"completed"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		result, err := b.db.ExecContext(r.Context(), `UPDATE calendar_events SET is_completed=$3,
			completed_at=CASE WHEN $3 THEN COALESCE(completed_at,now()) ELSE NULL END,
			completed_deadline=CASE WHEN $3 THEN COALESCE(completed_deadline,event_at) ELSE NULL END
			WHERE id=$1 AND chat_id=$2`, id, userID, req.Completed)
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		if n, _ := result.RowsAffected(); n == 0 {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodDelete && len(parts) == 1:
		result, err := b.db.ExecContext(r.Context(), `DELETE FROM calendar_events WHERE id=$1 AND chat_id=$2`, id, userID)
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		if n, _ := result.RowsAffected(); n == 0 {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, fmt.Sprintf("method %s not allowed", r.Method), http.StatusMethodNotAllowed)
	}
}
