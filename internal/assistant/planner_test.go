package assistant

import (
	"context"
	"homework-reminder-bot/internal/config"
	"testing"
	"time"
)

func TestIntervals(t *testing.T) {
	start := time.Date(2026, 12, 9, 9, 0, 0, 0, time.UTC)
	at := func(n int) time.Time { return start.Add(time.Duration(n) * time.Minute) }
	w := Interval{start, at(360)}
	busy := []Interval{{at(-30), at(10)}, {at(60), at(120)}, {at(80), at(180)}, {at(300), at(400)}}
	gaps := free(w, busy, 10)
	if len(gaps) != 2 || gaps[0] != (Interval{at(20), at(50)}) || gaps[1] != (Interval{at(190), at(290)}) {
		t.Fatal(gaps)
	}
	if gaps[0].overlaps(Interval{at(50), at(60)}) || !gaps[0].overlaps(Interval{at(49), at(60)}) {
		t.Fatal("half-open endpoints")
	}
}
func TestWednesday(t *testing.T) {
	now := time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC)
	p := defaults()
	p.Rest = 0
	p.Windows = []Window{{3, "14:00", "18:00"}, {6, "09:00", "18:00"}}
	d := Dashboard{Settings: p, Tasks: []Task{
		{ID: 1, Title: "English", Fixed: true, Deadline: now.Add(6 * time.Hour), Estimate: 60},
		{ID: 2, Title: "Go", Priority: "high", Deadline: now.AddDate(0, 0, 4).Add(-8 * time.Hour), Estimate: 420, Remaining: 420, Splittable: true},
	}}
	suggestions := d.plan(now)
	if len(suggestions) < 2 || suggestions[0].Start.Hour() != 15 || suggestions[0].minutes() != 180 || !d.Days[3].Overloaded || !d.allowed(suggestions[0], now) {
		t.Fatal(suggestions, d.Days)
	}
	if len(d.Blocks) != 0 {
		t.Fatal("automatically changed plans")
	}
	d.Settings.Windows = nil
	if len(d.plan(now)) != 0 {
		t.Fatal("assumed availability")
	}
	d.Settings = p
	d.Tasks[1].Blocked = true
	if len(d.plan(now)) != 0 {
		t.Fatal("ignored dependency")
	}
	d.Tasks[1].Blocked = false
	d.Tasks[1].Splittable = false
	if len(d.plan(now)) != 0 {
		t.Fatal("split indivisible task")
	}
}
func TestTimezone(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 3, 29, 0, 0, 0, 0, loc)
	if !wall(day, 150).IsZero() {
		t.Fatal("nonexistent time")
	}
	d := Dashboard{Settings: defaults()}
	d.Settings.Windows = []Window{{7, "01:00", "04:00"}}
	d.plan(day)
	if d.Days[0].Capacity != 120 || d.Days[1].Date != "2026-03-30" {
		t.Fatal(d.Days)
	}
}
func TestPrediction(t *testing.T) {
	stats := []Stat{{Category: "Go", Count: 1, Forecasts: 1, Ratio: 1.6}}
	if v, _ := predict(120, "Go", stats); v != 120 {
		t.Fatal(v)
	}
	stats[0].Count = 3
	stats[0].Forecasts = 3
	if v, c := predict(120, "Go", stats); v != 192 || c <= .4 {
		t.Fatal(v, c)
	}
	if v, _ := predict(120, "English", stats); v != 120 {
		t.Fatal(v)
	}
}
func TestPreferenceRanking(t *testing.T) {
	now := time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC)
	p := defaults()
	p.Windows = []Window{{3, "09:00", "11:00"}, {3, "14:00", "16:00"}}
	d := Dashboard{Settings: p, Tasks: []Task{{ID: 1, Title: "Go", Estimate: 60, Remaining: 60, Deadline: now.Add(10 * time.Hour)}}}
	if d.planWeek(now, true)[0].Start.Hour() != 9 {
		t.Fatal("unexpected default")
	}
	d.Memory = []Memory{{Name: "feedback/morning", Value: "-2", Observations: 2, Confidence: .4}}
	if d.planWeek(now, true)[0].Start.Hour() != 14 {
		t.Fatal("feedback ignored")
	}
	d.Settings.Preferred = "morning"
	if d.planWeek(now, true)[0].Start.Hour() != 9 {
		t.Fatal("explicit preference ignored")
	}
}

type mockAI struct {
	answer string
	calls  int
	data   any
}

func (m *mockAI) Complete(_ context.Context, _ int64, _ string, data any, _ int) ([]byte, error) {
	m.calls++
	m.data = data
	return []byte(m.answer), nil
}

type mockSearch struct{}

func (mockSearch) Similar(context.Context, int64, string, string) ([]Example, error) {
	return []Example{{"Go", "code", 180}}, nil
}
func TestBatchValidation(t *testing.T) {
	now := time.Now()
	d := Dashboard{Settings: defaults(), Tasks: []Task{{ID: 1, Title: "Go", Deadline: now.Add(time.Hour)}, {ID: 2, Title: "Read", Deadline: now.Add(time.Hour)}}}
	ai := &mockAI{answer: `{"estimates":[{"index":1,"minutes":30,"category":"reading","complexity":1,"stages":[]},{"index":0,"minutes":120,"category":"code","complexity":4,"stages":["tests"]}]}`}
	s := New(nil, config.Config{}, ai)
	s.SetRetriever(mockSearch{})
	got := s.assess(context.Background(), 7, d, now)
	if ai.calls != 1 || len(got) != 2 || got[0].Estimate != 120 || got[1].Estimate != 30 {
		t.Fatal(got)
	}
	for _, bad := range []string{`{"estimates":[],"sql":"DROP"}`, `{"estimates":[{"index":2,"minutes":-1}]}`, ai.answer + " {}"} {
		ai.answer = bad
		if len(s.assess(context.Background(), 7, d, now)) != 0 {
			t.Fatal(bad)
		}
	}
}
