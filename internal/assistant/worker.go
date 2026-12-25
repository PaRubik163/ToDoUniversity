package assistant

import (
	"context"
	"database/sql"
	"log"
	"time"
)

// A revision protects changes arriving during an analysis. The lease is
// independent of process lifetime and can be reclaimed after a restart.
type job struct {
	user, revision int64
	weekly         bool
}

func (s *Service) claim(ctx context.Context, now time.Time) (job, error) {
	var j job
	err := s.db.QueryRowContext(ctx, `WITH next AS (
 SELECT chat_id FROM assistant_jobs WHERE due<=$1::timestamptz-make_interval(secs=>$2)
 AND (locked_until IS NULL OR locked_until<=$1)
 ORDER BY due LIMIT 1 FOR UPDATE SKIP LOCKED)
 UPDATE assistant_jobs SET locked_until=$1::timestamptz+interval '2 minutes',attempts=attempts+1
 FROM next WHERE assistant_jobs.chat_id=next.chat_id RETURNING assistant_jobs.chat_id,revision,weekly`, now, s.cfg.AIDebounce.Seconds()).Scan(&j.user, &j.revision, &j.weekly)
	return j, err
}

func nextReview(now time.Time, p Settings) time.Time {
	day := midnight(now)
	for i := 0; i <= 1; i++ {
		for _, v := range []string{p.Morning, p.Evening} {
			at := wall(day, clock(v))
			if at.After(now) {
				return at
			}
		}
		day = day.AddDate(0, 0, 1)
	}
	return day
}
func nextWeek(now time.Time, p Settings) time.Time {
	day := midnight(now).AddDate(0, 0, (8-int(now.Weekday()))%7)
	at := wall(day, clock(p.Morning))
	if !at.After(now) {
		day = day.AddDate(0, 0, 7)
		at = wall(day, clock(p.Morning))
	}
	if at.IsZero() {
		return day.AddDate(0, 0, 1)
	}
	return at
}
func (s *Service) schedule(ctx context.Context, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT chat_id,next_week<=$1 FROM assistant_settings WHERE next_review<=$1 OR next_week<=$1 ORDER BY next_review LIMIT 100 FOR UPDATE SKIP LOCKED`, now)
	if err != nil {
		return err
	}
	var users []job
	for rows.Next() {
		var user job
		if err = rows.Scan(&user.user, &user.weekly); err != nil {
			rows.Close()
			return err
		}
		users = append(users, user)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	rows.Close()
	for _, entry := range users {
		user := entry.user
		p, err := settings(ctx, tx, user)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE assistant_settings SET next_review=$2,next_week=$3 WHERE chat_id=$1", user, nextReview(now, p), nextWeek(now, p)); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO assistant_jobs(chat_id,due,weekly) VALUES($1,now(),$2)
		ON CONFLICT(chat_id) DO UPDATE SET due=now(),revision=assistant_jobs.revision+1,weekly=assistant_jobs.weekly OR excluded.weekly`, user, entry.weekly)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (s *Service) runJob(ctx context.Context, now time.Time) error {
	j, err := s.claim(ctx, now)
	if err != nil {
		return err
	}
	work, cancel := context.WithTimeout(ctx, 60*time.Second)
	err = s.analyze(work, j.user, j.weekly)
	cancel()
	if err != nil {
		_, _ = s.db.ExecContext(ctx, `UPDATE assistant_jobs SET locked_until=NULL,due=now()+make_interval(mins=>least(60,attempts*2))
 WHERE chat_id=$1 AND revision=$2`, j.user, j.revision)
		return err
	}
	_, err = s.db.ExecContext(ctx, `WITH finished AS (DELETE FROM assistant_jobs WHERE chat_id=$1 AND revision=$2 AND locked_until=$3 RETURNING chat_id)
 UPDATE assistant_jobs SET locked_until=NULL WHERE chat_id=$1 AND revision<>$2 AND locked_until=$3`, j.user, j.revision, now.Add(2*time.Minute))
	return err
}

type Notify func(context.Context, int64, Recommendation) error

func (s *Service) deliver(ctx context.Context, notify Notify) error {
	var user, id int64
	err := s.db.QueryRowContext(ctx, `WITH next AS (
 SELECT r.id FROM assistant_recommendations r JOIN assistant_settings p ON p.chat_id=r.chat_id
	WHERE r.chat_id>0 AND p.enabled AND r.status='pending' AND r.starts>now() AND r.delivery='pending' AND r.retry_at<=now()
	AND NOT EXISTS(SELECT 1 FROM assistant_recommendations sent WHERE sent.chat_id=r.chat_id AND sent.delivery IN ('sent','sending') AND sent.retry_at>now()-interval '2 hours')
	ORDER BY r.starts,r.id LIMIT 1 FOR UPDATE OF r,p SKIP LOCKED)
 UPDATE assistant_recommendations r SET delivery='sending',attempts=attempts+1,retry_at=now()+interval '2 minutes'
 FROM next WHERE r.id=next.id RETURNING r.chat_id,r.id`).Scan(&user, &id)
	if err != nil {
		return err
	}
	d, err := s.Dashboard(ctx, user)
	if err == nil && d.Settings.Enabled {
		for _, r := range d.History {
			if r.ID != id || r.Status != "pending" || !d.allowed(r, s.now()) {
				continue
			}
			err = notify(ctx, user, r)
			if err == nil {
				_, err = s.db.ExecContext(ctx, "UPDATE assistant_recommendations SET delivery='sent',retry_at=now() WHERE id=$1 AND chat_id=$2", id, user)
				return err
			}
			break
		}
	}
	_, e := s.db.ExecContext(ctx, `UPDATE assistant_recommendations SET delivery=CASE WHEN attempts>=5 THEN 'failed' ELSE 'pending' END,
 retry_at=now()+make_interval(mins=>attempts*5) WHERE id=$1 AND chat_id=$2`, id, user)
	if e != nil {
		return e
	}
	return err
}
func (s *Service) Run(ctx context.Context, notify Notify) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			now := s.now().In(s.cfg.Timezone)
			if err := s.schedule(ctx, now); err != nil {
				log.Print("assistant scheduling failed")
			}
			_, _ = s.db.ExecContext(ctx, "UPDATE assistant_recommendations SET delivery='pending' WHERE delivery='sending' AND retry_at<now()")
			for i := 0; i < 20 && ctx.Err() == nil; i++ {
				err := s.runJob(ctx, s.now())
				if err == sql.ErrNoRows {
					break
				}
				if err != nil {
					log.Print("assistant analysis failed")
					break
				}
			}
			for i := 0; i < 20 && ctx.Err() == nil; i++ {
				if err := s.deliver(ctx, notify); err != nil {
					break
				}
			}
			timer.Reset(s.cfg.AIInterval)
		}
	}
}
