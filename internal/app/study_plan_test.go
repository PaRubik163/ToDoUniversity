package app

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestStudySlot(t *testing.T) {
	now := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	deadline := now.Truncate(24*time.Hour).AddDate(0, 0, 3)
	events := []studyEvent{
		{at: now.Add(time.Hour)},
		{at: now.Add(3 * time.Hour)},
	}
	slot := studySlot(now, deadline, events)
	if !slot.start.Equal(now.Add(4*time.Hour+30*time.Minute)) || slot.duration != 90*time.Minute {
		t.Fatalf("unexpected slot after classes: %+v", slot)
	}
	events = append(events, studyEvent{at: now.Add(6 * time.Hour), allDay: true})
	if slot := studySlot(now, deadline, events); !slot.start.Equal(now.AddDate(0, 0, 1)) {
		t.Fatalf("expected to skip the occupied day: %+v", slot)
	}
	if slot := studySlot(now, now.Add(-9*time.Hour), nil); !slot.start.IsZero() {
		t.Fatal("suggested a slot on the deadline day")
	}
}

func TestStudySuggestionPostgres(t *testing.T) {
	ctx, db := testPostgres(t)
	loc := time.FixedZone("Moscow", 3*3600)
	wednesday := time.Date(2026, 12, 30, 9, 0, 0, 0, loc)
	_, err := db.ExecContext(ctx, `INSERT INTO homework (chat_id, subject, title, priority, deadline)
		VALUES (42, 'Physics', 'Lab', 'high', $1), (42, '', 'Reading', 'low', $1)`, wednesday.AddDate(0, 0, 3).Add(-9*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO calendar_events (chat_id, title, event_at, all_day)
		VALUES (42, 'Busy', $1, true), (42, 'Class', $2, false)`, wednesday.AddDate(0, 0, -1), wednesday)
	if err != nil {
		t.Fatal(err)
	}
	var messages []string
	b := &Bot{db: db, client: &http.Client{Transport: draftTransport(func(r *http.Request) (*http.Response, error) {
		messages = append(messages, r.FormValue("text"))
		return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
	})}}
	b.sendStudySuggestions(ctx, wednesday.AddDate(0, 0, -1))
	b.sendStudySuggestions(ctx, wednesday)
	b.sendStudySuggestions(ctx, wednesday.Add(5*time.Minute))
	if len(messages) != 1 || !strings.Contains(messages[0], "Physics — Lab") ||
		!strings.Contains(messages[0], "10:30 to 12:00 today, try working on “Physics — Lab”") || !strings.Contains(messages[0], "02.01") {
		t.Fatalf("unexpected suggestions: %v", messages)
	}
	b.sendStudySuggestions(ctx, wednesday.AddDate(0, 0, 1))
	if len(messages) != 2 || !strings.Contains(messages[1], "Reading") {
		t.Fatalf("expected the next task: %v", messages)
	}
}
