package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"homework-reminder-bot/internal/config"
)

func TestCalendarPriority(t *testing.T) {
	value, err := calendarPriority(nil)
	if err != nil || value != "medium" {
		t.Fatalf("default priority: %q %v", value, err)
	}
	for _, input := range []string{"low", "medium", "high", " high "} {
		value, err := calendarPriority(&input)
		if err != nil || value != strings.TrimSpace(input) {
			t.Fatalf("valid priority %q: %v", input, err)
		}
	}
	for _, input := range []string{"", "urgent", "HIGH", "<script>"} {
		if _, err := calendarPriority(&input); err == nil {
			t.Fatalf("invalid priority %q accepted", input)
		}
	}
}

func TestInvalidEventPriorityRejectedBeforeDatabase(t *testing.T) {
	b := &Bot{config: config.Config{Timezone: time.UTC}}
	body := `{"title":"Lecture","event_at":"2026-12-08T09:00","priority":"urgent"}`
	for _, method := range []string{http.MethodPost, http.MethodPut} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, "/api/events", strings.NewReader(body))
		if method == http.MethodPost {
			b.handleEvents(w, r, 42)
		} else {
			_ = b.saveEventChanges(w, r, 42, 1)
		}
		if w.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d %s", method, w.Code, w.Body.String())
		}
	}
}
