package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type scheduleSlot struct {
	Weekday int    `json:"weekday"` // ISO weekday: Monday=1, Sunday=7.
	Time    string `json:"time"`
}

type eventScheduleRequest struct {
	Priority        *string        `json:"priority"`
	Title           string         `json:"title"`
	Month           string         `json:"month"`
	Schedule        []scheduleSlot `json:"schedule"`
	ReminderMinutes *int           `json:"reminder_minutes"`
}

type eventSchedule struct {
	Priority        string         `json:"priority"`
	ID              int64          `json:"id"`
	Title           string         `json:"title"`
	Month           string         `json:"month"`
	Schedule        []scheduleSlot `json:"schedule"`
	ReminderMinutes *int           `json:"reminder_minutes"`
}

func validateSchedule(req eventScheduleRequest, loc *time.Location, now time.Time) (time.Time, error) {
	if _, err := calendarPriority(req.Priority); err != nil {
		return time.Time{}, err
	}
	month, err := time.ParseInLocation("2006-01", req.Month, loc)
	current := time.Date(now.In(loc).Year(), now.In(loc).Month(), 1, 0, 0, 0, 0, loc)
	if err != nil || month.Format("2006-01") != req.Month || month.Before(current) || month.After(current.AddDate(1, 0, 0)) {
		return time.Time{}, fmt.Errorf("month must be the current month or within the next 12 months")
	}
	if strings.TrimSpace(req.Title) == "" || len(req.Title) > 300 || len(req.Schedule) == 0 || len(req.Schedule) > 7 {
		return time.Time{}, fmt.Errorf("title and 1 to 7 weekday times are required")
	}
	seen := make(map[int]bool)
	for _, slot := range req.Schedule {
		clock, err := time.Parse("15:04", slot.Time)
		if slot.Weekday < 1 || slot.Weekday > 7 || seen[slot.Weekday] || err != nil || clock.Format("15:04") != slot.Time {
			return time.Time{}, fmt.Errorf("each weekday must have one valid HH:MM time")
		}
		seen[slot.Weekday] = true
	}
	if req.ReminderMinutes != nil && (*req.ReminderMinutes < 0 || *req.ReminderMinutes > 10080) {
		return time.Time{}, fmt.Errorf("reminder_minutes must be between 0 and 10080")
	}
	return month, nil
}

type scheduledOccurrence struct {
	at         time.Time
	reminderAt *time.Time
}

func scheduleOccurrences(from, to time.Time, slots []scheduleSlot, reminderMinutes *int) ([]scheduledOccurrence, error) {
	clocks := make(map[int]time.Time)
	for _, slot := range slots {
		clock, err := time.Parse("15:04", slot.Time)
		if err != nil {
			return nil, err
		}
		clocks[slot.Weekday] = clock
	}
	var result []scheduledOccurrence
	for day := from; day.Before(to); day = day.AddDate(0, 0, 1) {
		weekday := (int(day.Weekday())+6)%7 + 1
		clock, ok := clocks[weekday]
		if !ok {
			continue
		}
		at := time.Date(day.Year(), day.Month(), day.Day(), clock.Hour(), clock.Minute(), 0, 0, day.Location())
		// A nonexistent local wall time during a DST jump must not silently move
		// an occurrence to a different hour. Skip that day's missing time.
		if at.Hour() != clock.Hour() || at.Minute() != clock.Minute() || at.Day() != day.Day() {
			continue
		}
		item := scheduledOccurrence{at: at}
		if reminderMinutes != nil {
			reminder := at.Add(-time.Duration(*reminderMinutes) * time.Minute)
			item.reminderAt = &reminder
		}
		result = append(result, item)
	}
	return result, nil
}

func (b *Bot) insertScheduleOccurrences(ctx context.Context, tx *sql.Tx, id, userID int64, title, priority string, from, to time.Time, slots []scheduleSlot, reminder *int) (int, error) {
	items, err := scheduleOccurrences(from, to, slots, reminder)
	if err != nil {
		return 0, err
	}
	for _, item := range items {
		if _, err := tx.ExecContext(ctx, `INSERT INTO calendar_events (chat_id,title,event_at,reminder_at,schedule_id,scheduled_for,priority)
			VALUES ($1,$2,$3,$4,$5,$3,$6) ON CONFLICT (schedule_id,scheduled_for) WHERE schedule_id IS NOT NULL DO NOTHING`, userID, title, item.at, item.reminderAt, id, priority); err != nil {
			return 0, err
		}
	}
	_, err = tx.ExecContext(ctx, `UPDATE calendar_schedules SET generated_through=$2::date WHERE id=$1`, id, to.Format("2006-01-02"))
	return len(items), err
}

func (b *Bot) handleEventSchedules(w http.ResponseWriter, r *http.Request, userID int64) {
	switch r.Method {
	case http.MethodGet:
		rows, err := b.db.QueryContext(r.Context(), `SELECT id,title,to_char(start_month,'YYYY-MM'),schedule,reminder_minutes,priority FROM calendar_schedules WHERE chat_id=$1 AND active ORDER BY id`, userID)
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		items := make([]eventSchedule, 0)
		for rows.Next() {
			var item eventSchedule
			var data []byte
			if err := rows.Scan(&item.ID, &item.Title, &item.Month, &data, &item.ReminderMinutes, &item.Priority); err != nil {
				http.Error(w, "database error", http.StatusInternalServerError)
				return
			}
			if err := json.Unmarshal(data, &item.Schedule); err != nil {
				http.Error(w, "database error", http.StatusInternalServerError)
				return
			}
			items = append(items, item)
		}
		if rows.Err() != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, items)
	case http.MethodPost:
		var req eventScheduleRequest
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		req.Title = strings.TrimSpace(req.Title)
		month, err := validateSchedule(req, b.config.Timezone, time.Now())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		priority, _ := calendarPriority(req.Priority) // Validated with the schedule above.
		tx, err := b.db.BeginTx(r.Context(), nil)
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()
		data, err := json.Marshal(req.Schedule)
		if err != nil {
			http.Error(w, "invalid schedule", http.StatusBadRequest)
			return
		}
		var id int64
		err = tx.QueryRowContext(r.Context(), `INSERT INTO calendar_schedules (chat_id,title,start_month,schedule,reminder_minutes,generated_through,priority)
			VALUES ($1,$2,$3::date,$4::jsonb,$5,$3::date,$6) RETURNING id`, userID, req.Title, month.Format("2006-01-02"), string(data), req.ReminderMinutes, priority).Scan(&id)
		if err != nil {
			log.Printf("create calendar schedule: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		count, err := b.insertScheduleOccurrences(r.Context(), tx, id, userID, req.Title, priority, month, month.AddDate(0, 1, 0), req.Schedule, req.ReminderMinutes)
		if err != nil {
			log.Printf("create scheduled events: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(); err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		writeJSON(w, map[string]any{"id": id, "created": count, "month": req.Month})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// Stopping preserves completed and past events, and removes only future open
// occurrences. Locking the schedule serializes stop, renewal and account linking.
func (b *Bot) handleStopEventSchedule(w http.ResponseWriter, r *http.Request, userID int64) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/api/event-schedules/"), 10, 64)
	if err != nil || id < 1 {
		http.Error(w, "invalid schedule id", http.StatusBadRequest)
		return
	}
	tx, err := b.db.BeginTx(r.Context(), nil)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(r.Context(), `UPDATE calendar_schedules SET active=FALSE WHERE id=$1 AND chat_id=$2 AND active`, id, userID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		http.NotFound(w, r)
		return
	}
	if _, err := tx.ExecContext(r.Context(), `DELETE FROM calendar_events WHERE schedule_id=$1 AND chat_id=$2 AND NOT is_completed AND event_at>=now()`, id, userID); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if err := tx.Commit(); err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (b *Bot) generateDueScheduleEvents(ctx context.Context, now time.Time) {
	now = now.In(b.config.Timezone)
	// Prepare the next month early enough for reminders up to seven days before
	// its first event (with an extra day for DST offset changes).
	horizon := now.AddDate(0, 0, 8)
	end := time.Date(horizon.Year(), horizon.Month()+1, 1, 0, 0, 0, 0, b.config.Timezone)
	rows, err := b.db.QueryContext(ctx, `SELECT id FROM calendar_schedules WHERE active AND generated_through<$1::date ORDER BY generated_through,id LIMIT 100`, end.Format("2006-01-02"))
	if err != nil {
		log.Printf("find due calendar schedules: %v", err)
		return
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			log.Printf("scan calendar schedule: %v", err)
			continue
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		log.Printf("read calendar schedules: %v", err)
	}
	rows.Close()
	for _, id := range ids {
		if err := b.extendEventSchedule(ctx, id, end); err != nil {
			log.Printf("extend calendar schedule %d: %v", id, err)
		}
	}
}

func (b *Bot) extendEventSchedule(ctx context.Context, id int64, end time.Time) error {
	tx, err := b.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var userID int64
	var title string
	var priority string
	var data []byte
	var from time.Time
	var reminder *int
	err = tx.QueryRowContext(ctx, `SELECT chat_id,title,schedule,generated_through,reminder_minutes,priority FROM calendar_schedules WHERE id=$1 AND active FOR UPDATE`, id).Scan(&userID, &title, &data, &from, &reminder, &priority)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	from = time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, b.config.Timezone)
	if !from.Before(end) {
		return nil
	}
	var slots []scheduleSlot
	if err := json.Unmarshal(data, &slots); err != nil {
		return err
	}
	if _, err := b.insertScheduleOccurrences(ctx, tx, id, userID, title, priority, from, end, slots, reminder); err != nil {
		return err
	}
	return tx.Commit()
}
