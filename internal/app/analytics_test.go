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
		FROM generate_series(-1,20) n
		UNION ALL
		SELECT 42, 'Finished', $2::timestamptz, true, $2::timestamptz
		FROM generate_series(1,67)
		UNION ALL
		SELECT 42, 'Finished late last month', $2::timestamptz - interval '1 hour', true, $2::timestamptz
		UNION ALL
		SELECT 42, 'Done', $3::timestamptz, true, $3::timestamptz
		FROM generate_series(1,67)
		UNION ALL
		SELECT 42, 'Done late', $3::timestamptz - interval '1 hour', true, $3::timestamptz
		FROM generate_series(1,8)
		UNION ALL
		SELECT 43, 'Other account', $3::timestamptz, true, $3::timestamptz`, now, start.Add(-time.Minute), now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `
        WITH inserted AS (
            INSERT INTO homework (chat_id, subject, title, deadline)
            VALUES (42, 'Math', 'Done today', $1),
                   (42, 'Math', 'Done late', $2)
            RETURNING id, deadline
        )
        INSERT INTO homework_status (homework_id, is_completed, completed_at, completed_deadline)
        SELECT id, TRUE, $1, deadline FROM inserted`, now, now.AddDate(0, 0, -1))
	if err != nil {
		t.Fatal(err)
	}
	summary := func(month string) apiAnalytics {
		t.Helper()
		w := httptest.NewRecorder()
		b.handleAnalytics(w, httptest.NewRequest("GET", "/api/analytics?month="+month, nil), 42)
		var data apiAnalytics
		if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
			t.Fatalf("summary: %d %s", w.Code, w.Body.String())
		}
		return data
	}
	data := summary(start.Format("2006-01"))
	if data.Uncompleted != 0 || data.Overdue != 0 || data.PreviousMonthTotal != 68 || data.CompletedThisMonth != 77 || data.CompletedOnTime != 68 || data.CompletedLate != 9 {
		t.Fatalf("unexpected totals: %+v", data)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO homework (chat_id, subject, title, deadline)
		VALUES (42, 'Math', 'Past', $1), (42, 'Math', 'Today', $2), (43, '', 'Other', $1)`,
		now.AddDate(0, 0, -1), now)
	if err != nil {
		t.Fatal(err)
	}
	data = summary(start.Format("2006-01"))
	if data.Uncompleted != 2 || data.Overdue != 1 || data.TotalUncompleted != 24 || data.TotalOverdue != 3 {
		t.Fatalf("open tasks: %d, overdue: %d", data.Uncompleted, data.Overdue)
	}
	previous := summary(start.AddDate(0, -1, 0).Format("2006-01"))
	if previous.CompletedThisMonth != 68 || previous.CompletedOnTime != 67 || previous.CompletedLate != 1 ||
		previous.Uncompleted != 2 || previous.Overdue != 1 {
		t.Fatalf("previous month totals: %+v", previous)
	}
	for _, data := range []apiAnalytics{data, previous} {
		for metric, count := range map[string]int{
			"week": data.CompletedThisWeek, "month": data.CompletedThisMonth, "on_time": data.CompletedOnTime, "late": data.CompletedLate,
			"total_uncompleted": data.TotalUncompleted, "total_overdue": data.TotalOverdue,
			"uncompleted": data.Uncompleted, "overdue": data.Overdue,
		} {
			w := httptest.NewRecorder()
			b.handleAnalyticsItems(w, httptest.NewRequest("GET", "/api/analytics/items?metric="+metric+"&month="+data.Month, nil), 42)
			var items []apiCompletedItem
			if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil || w.Code != 200 || len(items) != count {
				t.Fatalf("%s: expected %d, got %d, status %d, error %v", metric, count, len(items), w.Code, err)
			}
		}
	}
}

func TestAnalyticsMonthCompletionBreakdown(t *testing.T) {
	loc := time.FixedZone("Europe/Moscow", 3*3600)
	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, loc)
	counts := map[string]int{"2026-11-30": 68, "2026-12-01": 40, "2026-12-31": 37, "2027-01-01": 4}
	onTimeCounts := map[string]int{"2026-11-30": 67, "2026-12-01": 40, "2026-12-31": 28, "2027-01-01": 4}
	days, total, onTime, late := analyticsMonthCompletions(start, start.AddDate(0, 1, 0), counts, onTimeCounts)
	if len(days) != 31 || total != 77 || onTime != 68 || late != 9 {
		t.Fatalf("December: days=%d, total=%d, on time=%d, late=%d", len(days), total, onTime, late)
	}
	_, total, onTime, late = analyticsMonthCompletions(start.AddDate(0, -1, 0), start, counts, onTimeCounts)
	if total != 68 || onTime != 67 || late != 1 {
		t.Fatalf("November: total=%d, on time=%d, late=%d", total, onTime, late)
	}
	_, total, onTime, late = analyticsMonthCompletions(start.AddDate(0, 2, 0), start.AddDate(0, 3, 0), counts, onTimeCounts)
	if total != 0 || onTime != 0 || late != 0 {
		t.Fatalf("Empty month: total=%d, on time=%d, late=%d", total, onTime, late)
	}
}
