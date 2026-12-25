package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

type Interval struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

func (i Interval) minutes() int             { return int(i.End.Sub(i.Start) / time.Minute) }
func (i Interval) overlaps(j Interval) bool { return i.Start.Before(j.End) && j.Start.Before(i.End) }
func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
func wall(day time.Time, m int) time.Time {
	at := time.Date(day.Year(), day.Month(), day.Day(), m/60, m%60, 0, 0, day.Location())
	if at.Hour()*60+at.Minute() != m {
		return time.Time{}
	}
	return at
}
func free(window Interval, busy []Interval, rest int) []Interval {
	var result []Interval
	cursor := window.Start
	buffer := time.Duration(rest) * time.Minute
	for _, b := range busy {
		start, end := b.Start.Add(-buffer), b.End.Add(buffer)
		if !(Interval{start, end}).overlaps(Interval{cursor, window.End}) {
			continue
		}
		if start.After(cursor) {
			result = append(result, Interval{cursor, start})
		}
		if end.After(cursor) {
			cursor = end
		}
		if !cursor.Before(window.End) {
			break
		}
	}
	if cursor.Before(window.End) {
		result = append(result, Interval{cursor, window.End})
	}
	return result
}

type Day struct {
	Date       string     `json:"date"`
	Capacity   int        `json:"capacity"`
	Load       int        `json:"load"`
	Reserved   int        `json:"reserved"`
	Free       []Interval `json:"free"`
	Overloaded bool       `json:"overloaded"`
}
type Block struct {
	Interval
	Task int64 `json:"task"`
}
type Recommendation struct {
	ID    int64  `json:"id"`
	Task  int64  `json:"task"`
	Title string `json:"title"`
	Interval
	Deadline    time.Time `json:"deadline"`
	Status      string    `json:"status"`
	Explanation string    `json:"explanation"`
	Reason      string    `json:"reason"`
	Chosen      time.Time `json:"chosen"`
}
type Risk struct {
	Task    int64  `json:"task"`
	Missing int    `json:"missing"`
	Reason  string `json:"reason"`
}
type Dashboard struct {
	Settings Settings         `json:"settings"`
	Tasks    []Task           `json:"tasks"`
	Blocks   []Block          `json:"blocks"`
	Days     []Day            `json:"days"`
	History  []Recommendation `json:"history"`
	Stats    []Stat           `json:"stats"`
	Memory   []Memory         `json:"memory"`
	Risks    []Risk           `json:"risks"`
	Zone     string           `json:"zone"`
	Language string           `json:"language"`
}

func (s *Service) load(ctx context.Context, q queryer, user int64, now time.Time) (Dashboard, error) {
	d := Dashboard{Zone: s.cfg.Timezone.String()}
	var err error
	if err = q.QueryRowContext(ctx, "SELECT COALESCE((SELECT language FROM user_settings WHERE chat_id=$1),'ru')", user).Scan(&d.Language); err != nil {
		return d, err
	}
	if d.Settings, err = settings(ctx, q, user); err != nil {
		return d, err
	}
	if d.Tasks, err = s.tasks(ctx, q, user, now); err != nil {
		return d, err
	}
	if d.Stats, err = s.stats(ctx, q, user, now); err != nil {
		return d, err
	}
	if d.Memory, err = s.memory(ctx, q, user); err != nil {
		return d, err
	}
	rows, err := q.QueryContext(ctx, `SELECT task_id,starts,ends FROM assistant_blocks WHERE chat_id=$1 AND ends>$2 ORDER BY starts`, user, now.AddDate(0, 0, -30))
	if err != nil {
		return d, err
	}
	for rows.Next() {
		var b Block
		if err = rows.Scan(&b.Task, &b.Start, &b.End); err != nil {
			rows.Close()
			return d, err
		}
		b.Start, b.End = b.Start.In(now.Location()), b.End.In(now.Location())
		d.Blocks = append(d.Blocks, b)
	}
	if err = rows.Err(); err != nil {
		return d, err
	}
	rows.Close()
	rows, err = q.QueryContext(ctx, `SELECT r.id,r.task_id,t.title,r.starts,r.ends,r.deadline,r.status,r.explanation,r.reason,COALESCE(b.starts,r.starts)
 FROM assistant_recommendations r JOIN assistant_schedule t ON t.id=r.task_id AND t.chat_id=r.chat_id
 LEFT JOIN assistant_blocks b ON b.recommendation_id=r.id AND b.chat_id=r.chat_id
 WHERE r.chat_id=$1 ORDER BY (r.status='pending') DESC,r.id DESC LIMIT 100`, user)
	if err != nil {
		return d, err
	}
	defer rows.Close()
	for rows.Next() {
		var r Recommendation
		if err = rows.Scan(&r.ID, &r.Task, &r.Title, &r.Start, &r.End, &r.Deadline, &r.Status, &r.Explanation, &r.Reason, &r.Chosen); err != nil {
			return d, err
		}
		r.Start, r.End, r.Deadline, r.Chosen = r.Start.In(now.Location()), r.End.In(now.Location()), r.Deadline.In(now.Location()), r.Chosen.In(now.Location())
		d.History = append(d.History, r)
	}
	return d, rows.Err()
}
func (s *Service) Dashboard(ctx context.Context, user int64) (Dashboard, error) {
	now := s.now().In(s.cfg.Timezone)
	d, err := s.load(ctx, s.db, user, now)
	if err == nil {
		d.plan(now)
	}
	return d, err
}

func (d *Dashboard) calendar(now time.Time) map[int64]int {
	p := d.Settings
	today := midnight(now)
	var busy []Interval
	remaining := map[int64]int{}
	for _, t := range d.Tasks {
		if t.Completed {
			continue
		}
		remaining[t.ID] = t.Remaining
		if t.Fixed {
			busy = append(busy, Interval{t.Deadline, t.Deadline.Add(time.Duration(max(1, t.Estimate)) * time.Minute)})
		}
	}
	for _, b := range d.Blocks {
		if b.End.After(now) {
			busy = append(busy, b.Interval)
			remaining[b.Task] = max(0, remaining[b.Task]-b.unused(now))
		}
	}
	sort.Slice(busy, func(i, j int) bool { return busy[i].Start.Before(busy[j].Start) })
	d.Days = nil
	for n := 0; n < 7; n++ {
		day := today.AddDate(0, 0, n)
		end := day.AddDate(0, 0, 1)
		item := Day{Date: day.Format(time.DateOnly)}
		for _, b := range busy {
			if !b.Start.Before(end) || !b.End.After(day) {
				continue
			}
			from, to := b.Start, b.End
			if from.Before(day) {
				from = day
			}
			if to.After(end) {
				to = end
			}
			item.Reserved += int(to.Sub(from) / time.Minute)
		}
		item.Load = item.Reserved
		for _, w := range p.Windows {
			if w.Day != (int(day.Weekday())+6)%7+1 {
				continue
			}
			from, to := wall(day, clock(w.From)), wall(day, clock(w.To))
			if from.IsZero() || to.IsZero() || !to.After(from) {
				continue
			}
			item.Capacity += int(to.Sub(from) / time.Minute)
			if from.Before(now) {
				from = now.Truncate(time.Minute).Add(time.Minute)
			}
			if to.After(from) {
				item.Free = append(item.Free, free(Interval{from, to}, busy, p.Rest)...)
			}
		}
		item.Capacity = min(item.Capacity, p.Limit)
		d.Days = append(d.Days, item)
	}
	for _, t := range d.Tasks {
		if t.Completed || t.Fixed {
			continue
		}
		due := t.Deadline.Add(-time.Nanosecond)
		for i := range d.Days {
			if d.Days[i].Date == due.Format(time.DateOnly) {
				d.Days[i].Load += remaining[t.ID]
			}
		}
	}
	for i := range d.Days {
		day := &d.Days[i]
		day.Overloaded = day.Load > day.Capacity
	}
	return remaining
}

func (d *Dashboard) plan(now time.Time) []Recommendation {
	return d.planWeek(now, false)
}

func (d *Dashboard) planWeek(now time.Time, weekly bool) []Recommendation {
	remaining := d.calendar(now)
	d.Risks = nil
	var result []Recommendation
	p := d.Settings
	tasks := append([]Task(nil), d.Tasks...)
	sort.SliceStable(tasks, func(i, j int) bool {
		a, b := tasks[i], tasks[j]
		if a.Priority != b.Priority {
			return a.Priority == "high" || b.Priority == "low"
		}
		return a.Deadline.Before(b.Deadline)
	})
	slots := make([][]Interval, len(d.Days))
	budget := make([]int, len(d.Days))
	for i, day := range d.Days {
		slots[i] = append([]Interval(nil), day.Free...)
		budget[i] = max(0, day.Capacity-day.Reserved)
	}
	for _, t := range tasks {
		if t.Completed || t.Fixed {
			continue
		}
		need := remaining[t.ID]
		if t.Blocked || !t.Deadline.After(now) || t.Estimate == 0 {
			reason := "estimate"
			if t.Blocked {
				reason = "dependency"
			} else if !t.Deadline.After(now) {
				reason = "overdue"
			}
			d.Risks = append(d.Risks, Risk{t.ID, need, reason})
			continue
		}
		due := t.Deadline.Add(-time.Nanosecond).Format(time.DateOnly)
		index := len(d.Days)
		for i, day := range d.Days {
			if day.Date == due {
				index = i
			}
		}
		if index == len(d.Days) && need <= p.Session {
			continue
		}
		var order []int
		if index < len(d.Days) && !d.Days[index].Overloaded && need <= p.Session {
			order = append(order, index)
		}
		for i := 0; i < index; i++ {
			order = append(order, i)
		}
		if index < len(d.Days) && (len(order) == 0 || order[0] != index) {
			order = append(order, index)
		}
		for _, i := range order {
			rankWindows(slots[i], p, d.Memory, t.Category)
			for j := 0; j < len(slots[i]); {
				if need <= 0 {
					break
				}
				slot := slots[i][j]
				j++
				if slot.End.After(t.Deadline) {
					slot.End = t.Deadline
				}
				start := slot.Start
				if !start.After(now) {
					start = now.Truncate(time.Minute).Add(time.Minute)
				}
				for _, r := range d.History {
					if r.Task == t.ID && r.Status == "rejected" && r.Start.Equal(start) {
						start = r.End.Add(time.Duration(p.Rest) * time.Minute)
					}
				}
				length := min(need, p.Session, budget[i], int(slot.End.Sub(start)/time.Minute))
				if length <= 0 || (!t.Splittable && length < need) || (length < 15 && length < need) {
					continue
				}
				end := start.Add(time.Duration(length) * time.Minute)
				slots[i][j-1].Start = end.Add(time.Duration(p.Rest) * time.Minute)
				if slots[i][j-1].Start.Before(slot.End) {
					j--
				}
				budget[i] -= length
				need -= length
				if !weekly && i == index && remaining[t.ID] <= p.Session && !d.Days[i].Overloaded {
					continue
				}
				explanation := fmt.Sprintf("%s · %d мин. Дедлайн %s", t.Title, length, due)
				if d.Language == "en" {
					explanation = fmt.Sprintf("%s · %d min. Due %s", t.Title, length, due)
				}
				if index < len(d.Days) && i != index {
					explanation = fmt.Sprintf("%s · %d мин. Нагрузка %s снизится с %d до %d мин.", t.Title, length, due, d.Days[index].Load, max(0, d.Days[index].Load-length))
					if d.Language == "en" {
						explanation = fmt.Sprintf("%s · %d min. Workload on %s drops from %d to %d min.", t.Title, length, due, d.Days[index].Load, max(0, d.Days[index].Load-length))
					}
				}
				result = append(result, Recommendation{Task: t.ID, Title: t.Title, Interval: Interval{start, end}, Deadline: t.Deadline, Explanation: explanation, Status: "pending"})
			}
		}
		if need > 0 && index < len(d.Days) {
			d.Risks = append(d.Risks, Risk{t.ID, need, "capacity"})
		}
	}
	return result
}

func (d Dashboard) allowed(r Recommendation, now time.Time) bool {
	if !r.Start.After(now) || r.End.After(r.Deadline) || r.minutes() < 1 {
		return false
	}
	for _, t := range d.Tasks {
		if t.ID != r.Task {
			continue
		}
		if t.Fixed || t.Completed || t.Blocked || !t.Deadline.Equal(r.Deadline) || t.Remaining < r.minutes() || (!t.Splittable && t.Remaining != r.minutes()) {
			return false
		}
		for _, b := range d.Blocks {
			if b.Task == t.ID && b.End.After(now) {
				t.Remaining -= b.unused(now)
			}
		}
		if t.Remaining < r.minutes() {
			return false
		}
		for _, day := range d.Days {
			if day.Date != r.Start.Format(time.DateOnly) || day.Reserved+r.minutes() > day.Capacity || r.minutes() > d.Settings.Session {
				continue
			}
			for _, slot := range day.Free {
				if !r.Start.Before(slot.Start) && !r.End.After(slot.End) {
					return true
				}
			}
		}
	}
	return false
}

func (b Block) unused(now time.Time) int {
	if b.Start.Before(now) {
		b.Start = now
	}
	return max(0, b.minutes())
}

type Decision struct {
	ID     int64  `json:"id"`
	Action string `json:"action"`
	Time   string `json:"time"`
	Reason string `json:"reason"`
}

func (s *Service) Decide(ctx context.Context, user int64, v Decision) error {
	if v.ID < 1 || len(v.Reason) > 300 || (v.Action != "accepted" && v.Action != "rejected" && v.Action != "chosen") {
		return ErrInvalid
	}
	tx, err := s.begin(ctx, user)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := s.now().In(s.cfg.Timezone)
	d, err := s.load(ctx, tx, user, now)
	if err != nil {
		return err
	}
	d.calendar(now)
	for _, r := range d.History {
		if r.ID != v.ID {
			continue
		}
		if r.Status != "pending" {
			if r.Status == v.Action && (v.Action != "chosen" || r.Chosen.Format("2006-01-02T15:04") == v.Time) {
				return nil
			}
			return ErrConflict
		}
		if v.Action == "chosen" {
			at, err := time.ParseInLocation("2006-01-02T15:04", v.Time, s.cfg.Timezone)
			if err != nil || at.Format("2006-01-02T15:04") != v.Time {
				return ErrInvalid
			}
			r.End = at.Add(r.End.Sub(r.Start))
			r.Start = at
		}
		if v.Action != "rejected" {
			if !d.allowed(r, now) {
				return ErrConflict
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO assistant_blocks(chat_id,task_id,recommendation_id,starts,ends) VALUES($1,$2,$3,$4,$5)", user, r.Task, r.ID, r.Start, r.End)
			if err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, "UPDATE assistant_recommendations SET status=$3,reason=$4,decided=now() WHERE chat_id=$1 AND id=$2", user, r.ID, v.Action, v.Reason)
		if err != nil {
			return err
		}
		if err = enqueue(ctx, tx, user); err != nil {
			return err
		}
		return tx.Commit()
	}
	return ErrMissing
}

func (s *Service) Analyze(ctx context.Context, user int64) error {
	return s.analyze(ctx, user, false)
}

func (s *Service) analyze(ctx context.Context, user int64, weekly bool) error {
	now := s.now().In(s.cfg.Timezone)
	d, err := s.load(ctx, s.db, user, now)
	if err != nil {
		return err
	}
	estimates := s.assess(ctx, user, d, now)
	tx, err := s.begin(ctx, user)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, e := range estimates {
		stages, err := json.Marshal(e.Stages)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE assistant_tasks SET baseline=$3,estimate=$4,category=$5,complexity=$6,confidence=$7,stages=$8,assessed=($3>0)
 WHERE chat_id=$1 AND id=$2 AND NOT assessed AND EXISTS(SELECT 1 FROM assistant_schedule WHERE id=$2 AND chat_id=$1 AND title=$9 AND NOT completed)`, user, e.ID, e.Baseline, e.Estimate, e.Category, e.Complexity, e.Confidence, stages, e.Title)
		if err != nil {
			return err
		}
	}
	d, err = s.load(ctx, tx, user, now)
	if err != nil {
		return err
	}
	if err = learn(ctx, tx, user, d.Stats, d.History); err != nil {
		return err
	}
	d.Memory, err = s.memory(ctx, tx, user)
	if err != nil {
		return err
	}
	proposed := d.planWeek(now, weekly)
	for _, r := range d.History {
		if r.Status != "pending" {
			continue
		}
		if !d.allowed(r, now) {
			if _, err = tx.ExecContext(ctx, "UPDATE assistant_recommendations SET status='expired' WHERE chat_id=$1 AND id=$2", user, r.ID); err != nil {
				return err
			}
		}
	}
	for _, r := range proposed {
		_, err = tx.ExecContext(ctx, `INSERT INTO assistant_recommendations(chat_id,task_id,deadline,starts,ends,explanation)
 SELECT $1,$2,$3,$4,$5,$6 WHERE NOT EXISTS(SELECT 1 FROM assistant_recommendations WHERE chat_id=$1 AND status='pending' AND starts<$5 AND ends>$4)
 ON CONFLICT DO NOTHING`, user, r.Task, r.Deadline, r.Start, r.End, r.Explanation)
		if err != nil {
			return err
		}
	}
	if len(estimates) == 5 && estimates[4].Baseline > 0 {
		if err = enqueue(ctx, tx, user); err != nil {
			return err
		}
	}
	return tx.Commit()
}
