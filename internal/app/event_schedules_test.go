package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"homework-reminder-bot/internal/config"
)

func TestScheduleOccurrencesDifferentWeekdayTimes(t *testing.T) {
	loc := time.FixedZone("Moscow", 3*3600)
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, loc)
	reminder := 60
	items, err := scheduleOccurrences(start, start.AddDate(0, 1, 0), []scheduleSlot{{1, "09:00"}, {4, "15:30"}, {7, "00:15"}}, &reminder)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 13 {
		t.Fatalf("got %d occurrences, want 13", len(items))
	}
	counts := map[time.Weekday]int{}
	for _, item := range items {
		if item.at.Before(start) || !item.at.Before(start.AddDate(0, 1, 0)) {
			t.Fatalf("outside month: %v", item.at)
		}
		want := map[time.Weekday]string{time.Monday: "09:00", time.Thursday: "15:30", time.Sunday: "00:15"}[item.at.Weekday()]
		if item.at.Format("15:04") != want {
			t.Fatalf("wrong weekday/time: %v", item.at)
		}
		if item.reminderAt == nil || item.at.Sub(*item.reminderAt) != time.Hour {
			t.Fatalf("wrong reminder: %+v", item)
		}
		counts[item.at.Weekday()]++
	}
	if counts[time.Monday] != 4 || counts[time.Thursday] != 5 || counts[time.Sunday] != 4 {
		t.Fatal(counts)
	}
}

func TestScheduleMonthBoundariesAndLeapYear(t *testing.T) {
	for _, tc := range []struct {
		year  int
		month time.Month
		want  int
	}{{2028, 2, 29}, {2027, 2, 28}, {2026, 12, 31}} {
		start := time.Date(tc.year, tc.month, 1, 0, 0, 0, 0, time.UTC)
		slots := make([]scheduleSlot, 7)
		for i := range slots {
			slots[i] = scheduleSlot{i + 1, "00:00"}
		}
		zero := 0
		items, err := scheduleOccurrences(start, start.AddDate(0, 1, 0), slots, &zero)
		if err != nil || len(items) != tc.want {
			t.Fatalf("%d/%d: got %d: %v", tc.year, tc.month, len(items), err)
		}
		if !items[0].at.Equal(start) || items[len(items)-1].at.Day() != tc.want || !items[0].reminderAt.Equal(start) {
			t.Fatal("incorrect month boundaries or zero reminder")
		}
	}
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	items, err := scheduleOccurrences(start, start.AddDate(0, 1, 0), []scheduleSlot{{2, "00:05"}}, nil)
	if err != nil || len(items) != 5 || items[0].reminderAt != nil {
		t.Fatal("no-reminder schedule failed")
	}
}

func TestScheduleDSTKeepsWallTime(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2027, 3, 1, 0, 0, 0, 0, loc)
	items, err := scheduleOccurrences(start, start.AddDate(0, 1, 0), []scheduleSlot{{1, "09:00"}}, nil)
	if err != nil || len(items) != 5 {
		t.Fatalf("items=%v err=%v", items, err)
	}
	for _, item := range items {
		if item.at.Hour() != 9 {
			t.Fatalf("wall time drift: %v", item.at)
		}
	}
	_, firstOffset := items[0].at.Zone()
	_, lastOffset := items[len(items)-1].at.Zone()
	if firstOffset == lastOffset {
		t.Fatal("expected DST offset change")
	}
}

func TestValidateSchedule(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	base := eventScheduleRequest{Title: "Lecture", Month: "2026-12", Schedule: []scheduleSlot{{1, "09:00"}, {3, "15:30"}}}
	if _, err := validateSchedule(base, time.UTC, now); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		change func(*eventScheduleRequest)
	}{
		{"no days", func(r *eventScheduleRequest) { r.Schedule = nil }},
		{"duplicate day", func(r *eventScheduleRequest) { r.Schedule = []scheduleSlot{{1, "09:00"}, {1, "10:00"}} }},
		{"invalid weekday", func(r *eventScheduleRequest) { r.Schedule = []scheduleSlot{{0, "09:00"}} }},
		{"invalid time", func(r *eventScheduleRequest) { r.Schedule = []scheduleSlot{{1, "24:00"}} }},
		{"noncanonical time", func(r *eventScheduleRequest) { r.Schedule = []scheduleSlot{{1, "9:00"}} }},
		{"missing title", func(r *eventScheduleRequest) { r.Title = " " }},
		{"invalid priority", func(r *eventScheduleRequest) { v := "urgent"; r.Priority = &v }},
		{"past month", func(r *eventScheduleRequest) { r.Month = "2026-11" }},
		{"too far", func(r *eventScheduleRequest) { r.Month = "2028-01" }},
		{"invalid month", func(r *eventScheduleRequest) { r.Month = "2026-13" }},
		{"negative reminder", func(r *eventScheduleRequest) { v := -1; r.ReminderMinutes = &v }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := base
			tc.change(&req)
			if _, err := validateSchedule(req, time.UTC, now); err == nil {
				t.Fatal("invalid schedule accepted")
			}
		})
	}
}

func TestScheduleEndpointRejectsInvalidRequestBeforeDatabase(t *testing.T) {
	bot := &Bot{config: config.Config{Timezone: time.UTC}}
	for _, body := range []string{`{`, `{"title":"Lecture","month":"2026-13","schedule":[{"weekday":1,"time":"09:00"}]}`} {
		r := httptest.NewRequest(http.MethodPost, "/api/event-schedules", strings.NewReader(body))
		w := httptest.NewRecorder()
		bot.handleEventSchedules(w, r, 1)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
	}
}
