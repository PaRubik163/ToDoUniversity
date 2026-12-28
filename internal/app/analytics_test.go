package app

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"homework-reminder-bot/internal/config"
)

func TestAnalyticsListsAndPreviousMonth(t *testing.T) {
	ctx, db := testPostgres(t)
	loc := time.FixedZone("Europe/Moscow", 3*3600)
	b := &Bot{db: db, config: config.Config{Timezone: loc}}
	now := time.Now().In(loc)
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	_, err := db.ExecContext(ctx, `
		INSERT INTO calendar_events (chat_id, title, event_at, is_completed, completed_at)
		SELECT 42, 'Class', $1::timestamptz + n * interval '1 day', false, NULL
		FROM generate_series(1,22) n
		UNION ALL
		SELECT 42, 'Finished', $2::timestamptz, true, $2::timestamptz
		FROM generate_series(1,68)
		UNION ALL
		SELECT 42, 'Done', $3::timestamptz, true, $3::timestamptz
		FROM generate_series(1,43)
		UNION ALL
		SELECT 43, 'Other account', $3::timestamptz, true, $3::timestamptz`, now, start.Add(-time.Minute), now)
	if err != nil {
		t.Fatal(err)
	}
	summary := func() apiAnalytics {
		t.Helper()
		w := httptest.NewRecorder()
		b.handleAnalytics(w, httptest.NewRequest("GET", "/api/analytics", nil), 42)
		var data apiAnalytics
		if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
			t.Fatalf("summary: %d %s", w.Code, w.Body.String())
		}
		return data
	}
	data := summary()
	if data.Uncompleted != 0 || data.Overdue != 0 || data.PreviousMonthTotal != 68 || data.CompletedThisMonth != 43 {
		t.Fatalf("unexpected totals: %+v", data)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO homework (chat_id, subject, title, deadline)
		VALUES (42, 'Math', 'Past', $1), (42, 'Math', 'Today', $2), (43, '', 'Other', $1)`,
		now.AddDate(0, 0, -1), now)
	if err != nil {
		t.Fatal(err)
	}
	data = summary()
	if data.Uncompleted != 2 || data.Overdue != 1 {
		t.Fatalf("open tasks: %d, overdue: %d", data.Uncompleted, data.Overdue)
	}
	for metric, count := range map[string]int{
		"week": data.CompletedThisWeek, "month": data.CompletedThisMonth, "on_time": data.CompletedOnTime,
		"uncompleted": data.Uncompleted, "overdue": data.Overdue,
	} {
		w := httptest.NewRecorder()
		b.handleAnalyticsItems(w, httptest.NewRequest("GET", "/api/analytics/items?metric="+metric+"&month="+data.Month, nil), 42)
		var items []apiCompletedItem
		if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil || len(items) != count {
			t.Fatalf("%s: expected %d, got %d, status %d, error %v", metric, count, len(items), w.Code, err)
		}
	}
}
