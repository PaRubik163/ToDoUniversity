package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"homework-reminder-bot/internal/config"
	"homework-reminder-bot/internal/database"
)

// Set TEST_DATABASE_URL to run against PostgreSQL. All objects live in a unique
// temporary schema; this never migrates or modifies the connection's public schema.
func testPostgres(t *testing.T) (context.Context, *sql.DB) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	pgConfig, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	admin := stdlib.OpenDB(*pgConfig)
	t.Cleanup(func() { admin.Close() })
	schema := fmt.Sprintf("app_test_%d", time.Now().UnixNano())
	if _, err := admin.ExecContext(ctx, `CREATE SCHEMA `+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.ExecContext(context.Background(), `DROP SCHEMA `+schema+` CASCADE`); err != nil {
			t.Errorf("clean temporary schema: %v", err)
		}
	})
	pgConfig.RuntimeParams["search_path"] = schema
	db := stdlib.OpenDB(*pgConfig)
	t.Cleanup(func() { db.Close() })
	if err := database.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	return ctx, db
}

func TestCalendarSchedulePostgresLifecycle(t *testing.T) {
	ctx, db := testPostgres(t)
	loc := time.FixedZone("Europe/Moscow", 3*3600)
	now := time.Now().In(loc)
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	b := &Bot{db: db, config: config.Config{Timezone: loc}}
	reminder := 60
	priority := "high"
	req := eventScheduleRequest{Title: "Lecture", Priority: &priority, Month: month.Format("2006-01"), Schedule: []scheduleSlot{{1, "09:00"}, {4, "15:30"}}, ReminderMinutes: &reminder}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	b.handleEventSchedules(w, httptest.NewRequest(http.MethodPost, "/api/event-schedules", strings.NewReader(string(data))), 42)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	var result struct {
		ID      int64 `json:"id"`
		Created int   `json:"created"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	count := func() int {
		t.Helper()
		var n int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM calendar_events WHERE schedule_id=$1`, result.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	want, err := scheduleOccurrences(month, month.AddDate(0, 1, 0), req.Schedule, &reminder)
	if err != nil {
		t.Fatal(err)
	}
	if count() != len(want) || result.Created != len(want) {
		t.Fatalf("incorrect initial month count: %d", count())
	}
	var wrongReminders int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM calendar_events WHERE schedule_id=$1 AND event_at-reminder_at<>interval '1 hour'`, result.ID).Scan(&wrongReminders); err != nil || wrongReminders != 0 {
		t.Fatalf("reminder offsets: %d %v", wrongReminders, err)
	}
	// Concurrent renewal must serialize on the schedule and produce one copy.
	end := month.AddDate(0, 2, 0)
	done := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { done <- b.extendEventSchedule(ctx, result.ID, end) }()
	}
	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	want, err = scheduleOccurrences(month, end, req.Schedule, &reminder)
	if err != nil {
		t.Fatal(err)
	}
	if count() != len(want) {
		t.Fatalf("renewal duplicated or missed occurrences: %d want %d", count(), len(want))
	}
	var wrongPriority int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM calendar_events WHERE schedule_id=$1 AND priority<>'high'`, result.ID).Scan(&wrongPriority); err != nil || wrongPriority != 0 {
		t.Fatalf("recurring priority was lost: %d %v", wrongPriority, err)
	}
	var first, second int64
	rows, err := db.QueryContext(ctx, `SELECT id FROM calendar_events WHERE schedule_id=$1 ORDER BY id LIMIT 2`, result.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rows.Next() {
		err = rows.Scan(&first)
	}
	if err == nil && rows.Next() {
		err = rows.Scan(&second)
	}
	rows.Close()
	if err != nil || second == 0 {
		t.Fatal("missing occurrences")
	}
	// Individual rescheduling must retain the immutable occurrence key.
	at := now.AddDate(0, 2, 0).Format("2006-01-02T15:04")
	w = httptest.NewRecorder()
	b.handleEventItem(w, httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/events/%d/reschedule", first), strings.NewReader(`{"event_at":"`+at+`"}`)), 42)
	if w.Code != http.StatusNoContent {
		t.Fatalf("reschedule: %d %s", w.Code, w.Body.String())
	}
	var moved bool
	if err := db.QueryRowContext(ctx, `SELECT scheduled_for<>event_at FROM calendar_events WHERE id=$1`, first).Scan(&moved); err != nil || !moved {
		t.Fatalf("occurrence key changed: %v", err)
	}
	var movedPriority string
	if err := db.QueryRowContext(ctx, `SELECT priority FROM calendar_events WHERE id=$1`, first).Scan(&movedPriority); err != nil || movedPriority != "high" {
		t.Fatalf("rescheduling changed priority: %s %v", movedPriority, err)
	}
	w = httptest.NewRecorder()
	b.handleEventSchedules(w, httptest.NewRequest(http.MethodGet, "/api/event-schedules", nil), 42)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "15:30") {
		t.Fatalf("list: %s", w.Body.String())
	}
	// Give stop three categories: one completed, one past open, others future open.
	if _, err := db.ExecContext(ctx, `UPDATE calendar_events SET event_at=now()+interval '2 days' WHERE schedule_id=$1`, result.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE calendar_events SET is_completed=TRUE,completed_at=now() WHERE id=$1`, first); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE calendar_events SET event_at=now()-interval '1 hour' WHERE id=$1`, second); err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	b.handleStopEventSchedule(w, httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/event-schedules/%d", result.ID), nil), 999)
	if w.Code != http.StatusNotFound {
		t.Fatal("another user stopped the schedule")
	}
	w = httptest.NewRecorder()
	b.handleStopEventSchedule(w, httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/event-schedules/%d", result.ID), nil), 42)
	if w.Code != http.StatusNoContent || count() != 2 {
		t.Fatalf("stop should retain exactly past/completed events: %d %d", w.Code, count())
	}
	if err := b.extendEventSchedule(ctx, result.ID, month.AddDate(0, 3, 0)); err != nil {
		t.Fatal(err)
	}
	if count() != 2 {
		t.Fatal("stopped schedule renewed")
	}
}
