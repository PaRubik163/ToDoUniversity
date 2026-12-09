package app

import (
	"testing"
	"time"
)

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
