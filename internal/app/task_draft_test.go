package app

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestWeekdayDeadline(t *testing.T) {
	now := time.Date(2026, 12, 9, 14, 35, 0, 0, time.FixedZone("MSK", 3*3600))
	want := taskFields{"прочитать главу", "2026-12-12", "18:00", "2026-12-12T17:00"}
	got, ok := parseWeekdayDeadline("в субботу нужно прочитать главу до 18 напомни в 17", now)
	if !ok || got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	got, ok = parseWeekdayDeadline("В среду сдать проект до 9:15", now)
	if !ok || got.Date != "2026-12-16" || got.Time != "09:15" || got.Reminder != "" {
		t.Fatalf("wrong upcoming Wednesday: %+v", got)
	}
}

type draftTransport func(*http.Request) (*http.Response, error)

func (f draftTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPollReceivesDraftButtons(t *testing.T) {
	b := &Bot{client: &http.Client{Transport: draftTransport(func(r *http.Request) (*http.Response, error) {
		if got := r.FormValue("allowed_updates"); got != `["message","callback_query"]` {
			t.Errorf("unexpected update subscription: %s", got)
		}
		body := `{"ok":true,"result":[{"update_id":42,"callback_query":{"id":"abc","data":"edit:21","from":{"id":7},"message":{"chat":{"id":7,"type":"private"}}}}]}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	updates, err := b.getUpdates(context.Background(), 0)
	if err != nil || len(updates) != 1 || updates[0].Callback == nil {
		t.Fatalf("missing callback: %v %v", updates, err)
	}
	q := updates[0].Callback
	if q.Data != "edit:21" || q.ID != "abc" || q.From.ID != 7 || q.Message == nil || q.Message.Chat.ID != 7 {
		t.Fatalf("incorrect callback: %+v", q)
	}
}

func TestDraftSeparatesEventAndReminder(t *testing.T) {
	zone := time.FixedZone("MSK", 3*3600)
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, zone)
	f := taskFields{Title: "Лаба по физике", Date: "2026-12-11", Reminder: "2026-12-10T16:00"}
	at, r, day, ok := f.resolve(now)
	if !ok || !day || at.Day() != 11 || r == nil || r.Day() != 10 || r.Hour() != 16 {
		t.Fatal(at, r, day, ok)
	}
	f.Reminder = "2026-12-12T16:00"
	if _, _, _, ok := f.resolve(now); ok {
		t.Fatal("accepted late reminder")
	}
}
