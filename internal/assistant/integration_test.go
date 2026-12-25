package assistant

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"homework-reminder-bot/internal/config"
	"homework-reminder-bot/internal/database"
	"homework-reminder-bot/internal/repository/postgres"
)

func testService(t *testing.T, ai AIProvider) *Service {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	c, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	admin := stdlib.OpenDB(*c)
	schema := fmt.Sprintf("assistant_test_%d", time.Now().UnixNano())
	if _, err = admin.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	c.RuntimeParams["search_path"] = schema
	db := stdlib.OpenDB(*c)
	t.Cleanup(func() {
		db.Close()
		if _, err = admin.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
		admin.Close()
	})
	if err = database.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	return New(db, config.Config{Timezone: time.UTC, AIEnabled: true, GroqKey: "test", GroqModel: "openai/gpt-oss-20b", AIUserLimit: 2, AIRequestLimit: 3, AITokenLimit: 10000}, ai)
}
func exec(t *testing.T, s *Service, query string, args ...any) {
	t.Helper()
	if _, err := s.db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}
func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func TestPostgresWednesday(t *testing.T) {
	ctx := context.Background()
	s := testService(t, nil)
	now := time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	p := defaults()
	p.Rest = 0
	p.Windows = []Window{{3, "14:00", "18:00"}, {6, "09:00", "18:00"}}
	check(t, s.SaveSettings(ctx, 7, p))
	exec(t, s, "INSERT INTO calendar_events(chat_id,title,event_at) VALUES(7,'English','2026-12-09 14:00+00')")
	exec(t, s, "INSERT INTO homework(chat_id,subject,title,deadline,priority) VALUES(7,'Code','Go','2026-12-12 00:00+00','high')")
	check(t, s.SetTask(ctx, 7, Metadata{Task: 2, Minutes: 420, Category: "Code", Splittable: true}))
	check(t, s.Analyze(ctx, 7))
	check(t, s.Analyze(ctx, 7))
	d, err := s.Dashboard(ctx, 7)
	check(t, err)
	if len(d.Blocks) != 0 || len(d.History) != 3 {
		t.Fatal(d.Blocks, d.History)
	}
	var first, second Recommendation
	for _, r := range d.History {
		if r.Start.Weekday() == time.Wednesday {
			first = r
		} else {
			second = r
		}
	}
	if first.minutes() != 180 || first.Start.Hour() != 15 {
		t.Fatal(first)
	}
	v := Decision{ID: first.ID, Action: "accepted"}
	if !errors.Is(s.Decide(ctx, 8, v), ErrMissing) {
		t.Fatal("cross-account acceptance")
	}
	done := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { done <- s.Decide(ctx, 7, v) }()
	}
	check(t, <-done)
	check(t, <-done)
	check(t, s.Decide(ctx, 7, Decision{ID: second.ID, Action: "rejected", Reason: "busy"}))
	d, err = s.Dashboard(ctx, 7)
	check(t, err)
	if len(d.Blocks) != 1 || d.Days[3].Load != 240 || d.Days[0].Load != 240 {
		t.Fatal(d.Days, d.Blocks)
	}
	var deadline time.Time
	check(t, s.db.QueryRow("SELECT deadline FROM homework").Scan(&deadline))
	if !deadline.Equal(time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)) {
		t.Fatal(deadline)
	}
	for _, r := range d.History {
		if r.Status == "pending" {
			if !errors.Is(s.Decide(ctx, 7, Decision{ID: r.ID, Action: "chosen", Time: "2026-12-09T15:00"}), ErrConflict) {
				t.Fatal("overlap")
			}
			exec(t, s, "UPDATE homework SET deadline='2026-12-11' WHERE chat_id=7")
			if !errors.Is(s.Decide(ctx, 7, Decision{ID: r.ID, Action: "accepted"}), ErrConflict) {
				t.Fatal("stale deadline")
			}
		}
	}
}
func TestPostgresSessionsAndRAG(t *testing.T) {
	ctx := context.Background()
	ai := &mockAI{answer: `{"estimates":[{"index":0,"category":"code","minutes":120,"complexity":4,"stages":["tests"]}]}`}
	s := testService(t, ai)
	for i, minutes := range []int{180, 150, 200} {
		exec(t, s, "INSERT INTO homework(chat_id,subject,title,deadline) VALUES(7,'code','Go service',now()+interval '2 days')")
		id := int64(i + 1)
		check(t, s.SetTask(ctx, 7, Metadata{Task: id, Minutes: 120, Category: "code", Splittable: true}))
		key := fmt.Sprint(id)
		w := Work{Task: id, Key: key, Action: "manual", Minutes: minutes}
		check(t, s.Work(ctx, 7, w))
		check(t, s.Work(ctx, 7, w))
		check(t, s.Work(ctx, 7, Work{Task: id, Key: key + "done", Action: "finish"}))
	}
	exec(t, s, "INSERT INTO homework(chat_id,subject,title,deadline) VALUES(8,'code','private',now()+interval '2 days'),(7,'code','Go service',now()+interval '2 days')")
	check(t, s.Analyze(ctx, 7))
	d, err := s.Dashboard(ctx, 7)
	check(t, err)
	if len(d.Tasks) != 4 || d.Tasks[0].Estimate != 177 || d.Stats[0].Mean != 177 || d.Stats[0].Median != 180 || ai.calls != 1 {
		t.Fatal(d.Tasks, d.Stats)
	}
	if len(d.Memory) < 1 || d.Memory[0].Confirmed || d.Memory[0].Observations != 3 {
		t.Fatal(d.Memory)
	}
	if strings.Contains(fmt.Sprint(ai.data), "private") {
		t.Fatal("leak")
	}
	examples := ai.data.(map[string]any)["history"].([]Example)
	if len(examples) != 3 {
		t.Fatal(examples)
	}
	check(t, s.Remember(ctx, 7, d.Memory[0], true))
	check(t, s.Analyze(ctx, 7))
	d, err = s.Dashboard(ctx, 7)
	check(t, err)
	if len(d.Memory) != 0 || ai.calls != 1 {
		t.Fatal(d.Memory)
	}
	if !errors.Is(s.Work(ctx, 8, Work{Task: 5, Action: "start", Key: "i"}), ErrMissing) {
		t.Fatal("cross-account work")
	}
	check(t, s.Work(ctx, 7, Work{Task: 5, Action: "start", Key: "a"}))
	exec(t, s, "UPDATE assistant_sessions SET started=now()-interval '5 minutes' WHERE task_id=5")
	check(t, s.Work(ctx, 7, Work{Task: 5, Action: "pause", Key: "b"}))
	check(t, s.Work(ctx, 7, Work{Task: 5, Action: "resume", Key: "c"}))
	check(t, s.Work(ctx, 7, Work{Task: 5, Action: "finish", Key: "d"}))
	d, err = s.Dashboard(ctx, 7)
	check(t, err)
	for _, v := range d.Tasks {
		if v.ID == 5 && (v.Actual != 5 || v.Running || !v.Completed) {
			t.Fatal(v)
		}
	}
}
func TestPostgresRecurringAndRecovery(t *testing.T) {
	ctx := context.Background()
	s := testService(t, nil)
	exec(t, s, "INSERT INTO homework(chat_id,subject,title,deadline,recurrence,recurrence_days) VALUES(7,'code','Go','2026-12-09 00:00+00','weekly','{3,5}')")
	check(t, s.SetTask(ctx, 7, Metadata{Task: 1, Minutes: 90, Category: "Go", Splittable: true}))
	check(t, s.Work(ctx, 7, Work{Task: 1, Action: "finish", Key: "1"}))
	var deadline time.Time
	var estimate int
	check(t, s.db.QueryRow("SELECT deadline,estimate FROM assistant_schedule WHERE NOT completed").Scan(&deadline, &estimate))
	if deadline.UTC().Day() != 11 || estimate != 90 {
		t.Fatal(deadline, estimate)
	}
	now := time.Now()
	j, err := s.claim(ctx, now)
	check(t, err)
	if j.user != 7 {
		t.Fatal(j)
	}
	restarted := New(s.db, s.cfg, nil)
	if _, err = restarted.claim(ctx, now); err != sql.ErrNoRows {
		t.Fatal(err)
	}
	check(t, restarted.runJob(ctx, now.Add(3*time.Minute)))
	if _, err = s.claim(ctx, now.Add(10*time.Minute)); err != sql.ErrNoRows {
		t.Fatal(err)
	}
}
func TestPostgresLink(t *testing.T) {
	ctx := context.Background()
	s := testService(t, nil)
	exec(t, s, "INSERT INTO auth_accounts(id,email,password_hash) VALUES(-1,'user@example.org','test')")
	exec(t, s, "INSERT INTO auth_link_codes VALUES($1,-1,now()+interval '1 day',now())", []byte("test"))
	exec(t, s, "INSERT INTO homework(chat_id,subject,title,deadline) VALUES(-1,'Go','test',now()),(-1,'Go','test2',now())")
	check(t, s.SetTask(ctx, -1, Metadata{Task: 2, Depends: []int64{1}}))
	check(t, s.Work(ctx, -1, Work{Task: 1, Action: "manual", Minutes: 35, Key: "a"}))
	check(t, s.Remember(ctx, -1, Memory{Name: "test", Value: "test"}, false))
	check(t, postgres.NewAuthRepository(s.db).LinkTelegramAccount(ctx, []byte("test"), 77))
	d, err := s.Dashboard(ctx, 77)
	check(t, err)
	if len(d.Tasks) != 2 || len(d.Memory) != 1 || !d.Tasks[1].Blocked || d.Tasks[0].Actual != 35 {
		t.Fatal(d)
	}
}

func TestPostgresWeeklyDelivery(t *testing.T) {
	ctx := context.Background()
	s := testService(t, nil)
	now := time.Now().UTC()
	p := defaults()
	p.Windows = []Window{{Day: int(now.Weekday()) + 1, From: "09:00", To: "18:00"}}
	p.Enabled = true
	check(t, s.SaveSettings(ctx, 9, p))
	exec(t, s, "INSERT INTO homework(chat_id,subject,title,deadline) VALUES(9,'Go','test',$1)", now.AddDate(0, 0, 1))
	check(t, s.SetTask(ctx, 9, Metadata{Task: 1, Minutes: 45, Splittable: true}))
	exec(t, s, "UPDATE assistant_settings SET next_week=now()-interval '1 minute'")
	check(t, s.schedule(ctx, now.Add(time.Minute)))
	check(t, s.runJob(ctx, now.Add(time.Minute)))
	var sent int
	notify := func(_ context.Context, id int64, r Recommendation) error {
		if id != 9 || r.minutes() != 45 {
			t.Fatal(id, r)
		}
		sent++
		return nil
	}
	check(t, s.deliver(ctx, notify))
	if err := s.deliver(ctx, notify); err != sql.ErrNoRows || sent != 1 {
		t.Fatal(err, sent)
	}
}

func TestPostgresLimitsAndDependencies(t *testing.T) {
	ctx := context.Background()
	s := testService(t, nil)
	exec(t, s, "INSERT INTO homework(chat_id,subject,title,deadline) VALUES(1,'Go','one',now()),(1,'Go','two',now()),(2,'Go','other',now())")
	check(t, s.SetTask(ctx, 1, Metadata{Task: 1, Depends: []int64{2}}))
	if !errors.Is(s.SetTask(ctx, 1, Metadata{Task: 2, Depends: []int64{1}}), ErrInvalid) {
		t.Fatal("cycle")
	}
	if !errors.Is(s.SetTask(ctx, 1, Metadata{Task: 2, Depends: []int64{3}}), ErrInvalid) {
		t.Fatal("other owner")
	}
	if !errors.Is(s.Work(ctx, 1, Work{Task: 1, Action: "start", Key: "1"}), ErrConflict) {
		t.Fatal("blocked")
	}
	check(t, s.Work(ctx, 1, Work{Task: 2, Action: "start", Key: "2"}))
	if !errors.Is(s.Work(ctx, 1, Work{Task: 2, Action: "manual", Minutes: 20, Key: "3"}), ErrConflict) {
		t.Fatal("manual during work")
	}
	check(t, s.Work(ctx, 1, Work{Task: 2, Action: "finish", Key: "4"}))
	check(t, s.Work(ctx, 1, Work{Task: 1, Action: "start", Key: "1"}))
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestPostgresGroqLimits(t *testing.T) {
	s := testService(t, nil)
	g := NewGroq(s.db, s.cfg).(*Groq)
	var calls atomic.Int32
	g.client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		n := calls.Add(1)
		if n == 3 {
			return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": []string{"60"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"finish_reason":"stop","message":{"content":"{}"}}],"usage":{"total_tokens":25}}`))}, nil
	})
	call := func(user int64, data int) error {
		_, err := g.Complete(context.Background(), user, "test", data, 50)
		return err
	}
	check(t, call(1, 1))
	check(t, call(1, 1))
	check(t, call(1, 2))
	if call(1, 3) == nil || calls.Load() != 2 {
		t.Fatal("user quota")
	}
	if call(2, 1) == nil || call(2, 2) == nil || calls.Load() != 3 {
		t.Fatal("429 breaker")
	}
	g.blockedUntil = time.Time{}
	if call(3, 1) == nil || calls.Load() != 3 {
		t.Fatal("global quota")
	}
	var usage int
	check(t, s.db.QueryRow("SELECT sum(reported) FROM assistant_usage").Scan(&usage))
	if usage != 50 {
		t.Fatal(usage)
	}
}
