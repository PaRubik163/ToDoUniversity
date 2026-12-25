package assistant

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

type Window struct {
	Day  int    `json:"day"`
	From string `json:"from"`
	To   string `json:"to"`
}
type Settings struct {
	Windows   []Window `json:"windows"`
	Morning   string   `json:"morning"`
	Evening   string   `json:"evening"`
	Enabled   bool     `json:"enabled"`
	Rest      int      `json:"rest"`
	Limit     int      `json:"limit"`
	Session   int      `json:"session"`
	Preferred string   `json:"preferred"`
}

func defaults() Settings {
	return Settings{Morning: "09:00", Evening: "19:00", Rest: 15, Limit: 360, Session: 180}
}
func clock(v string) int {
	t, e := time.Parse("15:04", v)
	if e != nil || t.Format("15:04") != v {
		return -1
	}
	return t.Hour()*60 + t.Minute()
}
func (p Settings) valid() bool {
	if clock(p.Morning) < 0 || clock(p.Evening) <= clock(p.Morning) || p.Rest < 0 || p.Rest > 120 || p.Limit < 30 || p.Limit > 1440 || p.Session < 15 || p.Session > p.Limit || len(p.Windows) > 28 {
		return false
	}
	if p.Preferred != "" && p.Preferred != "morning" && p.Preferred != "afternoon" && p.Preferred != "evening" {
		return false
	}
	for i, w := range p.Windows {
		if w.Day < 1 || w.Day > 7 || clock(w.From) < 0 || clock(w.To) <= clock(w.From) {
			return false
		}
		for _, v := range p.Windows[:i] {
			if v.Day == w.Day && w.From < v.To && v.From < w.To {
				return false
			}
		}
	}
	return true
}
func (s *Service) SaveSettings(ctx context.Context, user int64, p Settings) error {
	if !p.valid() {
		return ErrInvalid
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	tx, err := s.begin(ctx, user)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO assistant_settings(chat_id,preferences,enabled,next_review,next_week) VALUES($1,$2,$3,now(),$4)
 ON CONFLICT(chat_id) DO UPDATE SET preferences=$2,enabled=$3,next_review=now(),next_week=$4`, user, data, p.Enabled, nextWeek(s.now().In(s.cfg.Timezone), p))
	if err != nil {
		return err
	}
	if err = enqueue(ctx, tx, user); err != nil {
		return err
	}
	return tx.Commit()
}
func settings(ctx context.Context, q queryer, user int64) (Settings, error) {
	p := defaults()
	var data []byte
	err := q.QueryRowContext(ctx, "SELECT preferences FROM assistant_settings WHERE chat_id=$1", user).Scan(&data)
	if err == sql.ErrNoRows {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	return p, json.Unmarshal(data, &p)
}

type Memory struct {
	Name         string  `json:"name"`
	Value        string  `json:"value"`
	Confirmed    bool    `json:"confirmed"`
	Observations int     `json:"observations"`
	Confidence   float64 `json:"confidence"`
}

func (s *Service) Remember(ctx context.Context, user int64, m Memory, remove bool) error {
	m.Name = strings.TrimSpace(m.Name)
	m.Value = strings.TrimSpace(m.Value)
	if m.Name == "" || len(m.Name) > 240 || len(m.Value) > 360 || (!remove && m.Value == "") {
		return ErrInvalid
	}
	tx, err := s.begin(ctx, user)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO assistant_memory(chat_id,name,value,confirmed,hidden) VALUES($1,$2,$3,true,$4)
 ON CONFLICT(chat_id,name) DO UPDATE SET value=$3,confirmed=true,hidden=$4,confidence=1,observations=0`, user, m.Name, m.Value, remove)
	if err != nil {
		return err
	}
	if err = enqueue(ctx, tx, user); err != nil {
		return err
	}
	return tx.Commit()
}

type Stat struct {
	Category  string  `json:"category"`
	Period    string  `json:"period"`
	Count     int     `json:"count"`
	Forecasts int     `json:"forecasts"`
	Mean      int     `json:"mean"`
	Median    int     `json:"median"`
	Ratio     float64 `json:"ratio"`
	Overrun   float64 `json:"overrun"`
	Moves     float64 `json:"moves"`
}

func period(hour int) string {
	if hour < 12 {
		return "morning"
	}
	if hour < 18 {
		return "afternoon"
	}
	return "evening"
}
func (s *Service) stats(ctx context.Context, q queryer, user int64, now time.Time) ([]Stat, error) {
	rows, err := q.QueryContext(ctx, `WITH data AS (
 SELECT t.category,t.baseline,t.moves,a.seconds/60.0 AS minutes,
 CASE WHEN a.first_start IS NULL THEN 'manual' WHEN extract(hour FROM a.first_start AT TIME ZONE $2)<12 THEN 'morning'
 WHEN extract(hour FROM a.first_start AT TIME ZONE $2)<18 THEN 'afternoon' ELSE 'evening' END AS part,
 exp(-greatest(0,extract(epoch FROM $3::timestamptz-t.completed_at))/7776000) AS weight
 FROM assistant_schedule t JOIN assistant_actual a ON t.id=a.task_id AND t.chat_id=a.chat_id
 WHERE t.chat_id=$1 AND t.completed AND a.seconds>=60 AND t.completed_at>=$3::timestamptz-interval '365 days')
 SELECT category,COALESCE(part,''),count(*),count(*) FILTER(WHERE baseline>0),round(avg(minutes)),round(percentile_cont(0.5) WITHIN GROUP (ORDER BY minutes)),
 COALESCE(sum(weight*least(4,greatest(0.25,minutes/nullif(baseline,0))))/nullif(sum(weight) FILTER(WHERE baseline>0),0),1),
 COALESCE(avg((minutes>baseline)::int) FILTER(WHERE baseline>0),0),avg((moves>0)::int)
 FROM data GROUP BY GROUPING SETS ((category),(category,part)) ORDER BY count(*) DESC,category,part NULLS FIRST`, user, s.cfg.Timezone.String(), now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var stats []Stat
	for rows.Next() {
		var st Stat
		if err = rows.Scan(&st.Category, &st.Period, &st.Count, &st.Forecasts, &st.Mean, &st.Median, &st.Ratio, &st.Overrun, &st.Moves); err != nil {
			return nil, err
		}
		stats = append(stats, st)
	}
	return stats, rows.Err()
}
func predict(base int, category string, stats []Stat) (int, float64) {
	for _, st := range stats {
		if st.Period == "" && st.Category == category && st.Forecasts >= 2 {
			weight := math.Min(1, float64(st.Forecasts)/3)
			return min(43200, max(1, int(math.Round(float64(base)*(1+weight*(st.Ratio-1)))))), math.Min(.95, .5+float64(st.Forecasts)*.05)
		}
	}
	return base, .4
}
func (s *Service) memory(ctx context.Context, q queryer, user int64) ([]Memory, error) {
	rows, err := q.QueryContext(ctx, `SELECT name,value,confirmed,observations,confidence FROM assistant_memory WHERE chat_id=$1 AND NOT hidden ORDER BY confirmed DESC,observations DESC,name`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Memory
	for rows.Next() {
		var m Memory
		if err = rows.Scan(&m.Name, &m.Value, &m.Confirmed, &m.Observations, &m.Confidence); err != nil {
			return nil, err
		}
		items = append(items, m)
	}
	return items, rows.Err()
}
func learn(ctx context.Context, tx *sql.Tx, user int64, stats []Stat, history []Recommendation) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM assistant_memory WHERE chat_id=$1 AND NOT confirmed", user); err != nil {
		return err
	}
	save := func(name, value string, count int) error {
		if count < 2 {
			return nil
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO assistant_memory(chat_id,name,value,observations,confidence) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT DO NOTHING`, user, name, value, count, math.Min(.95, float64(count)/(float64(count)+3)))
		return err
	}
	for _, st := range stats {
		if st.Count < 2 || st.Period == "manual" {
			continue
		}
		name := "category/" + st.Category
		if st.Period != "" {
			name += "/" + st.Period
		}
		if err := save(name, fmt.Sprintf("mean %d min, median %d min, overrun %.0f%%, moved %.0f%%", st.Mean, st.Median, 100*st.Overrun, 100*st.Moves), st.Count); err != nil {
			return err
		}
	}
	type feedback struct{ score, count int }
	votes := map[string]feedback{}
	for _, r := range history {
		if r.Status == "pending" || r.Status == "expired" {
			continue
		}
		key := period(r.Start.Hour())
		if r.Status == "chosen" {
			key = period(r.Chosen.Hour())
		}
		v := votes[key]
		v.count++
		if r.Status == "rejected" {
			v.score--
		} else {
			v.score++
		}
		votes[key] = v
	}
	for key, v := range votes {
		if err := save("feedback/"+key, fmt.Sprint(v.score), v.count); err != nil {
			return err
		}
	}
	return nil
}

func rankWindows(windows []Interval, p Settings, mem []Memory, category string) {
	score := func(t time.Time) float64 {
		part := period(t.Hour())
		var priority float64
		if p.Preferred == part {
			priority = 10
		}
		for _, m := range mem {
			if m.Name == "feedback/"+part {
				var n int
				if _, err := fmt.Sscan(m.Value, &n); err == nil {
					priority += float64(n) * m.Confidence
				}
			}
			if m.Name == "category/"+category+"/"+part {
				priority += m.Confidence
			}
		}
		return priority
	}
	sort.SliceStable(windows, func(i, j int) bool { return score(windows[i].Start) > score(windows[j].Start) })
}
