package app

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
)

type reportPeriod struct {
	kind       string
	start, end time.Time
}

// Completed periods are half-open intervals in BOT_TIMEZONE. Month weeks are
// Monday–Sunday, clipped to the month so no day is counted twice.
func completedReportPeriods(after, now time.Time) []reportPeriod {
	loc := now.Location()
	after = after.In(loc)
	day := time.Date(after.Year(), after.Month(), after.Day()+1, 0, 0, 0, 0, loc)
	var periods []reportPeriod
	for ; !day.After(now); day = day.AddDate(0, 0, 1) {
		if day.Weekday() == time.Monday {
			periods = append(periods, reportPeriod{"week", day.AddDate(0, 0, -7), day})
		}
		if day.Day() == 1 {
			periods = append(periods, reportPeriod{"month", day.AddDate(0, -1, 0), day})
		}
	}
	return periods
}

func (b *Bot) scheduleReports(ctx context.Context, now time.Time) error {
	tx, err := b.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var after time.Time
	if err := tx.QueryRowContext(ctx, `SELECT scheduled_through FROM report_scheduler WHERE id=TRUE FOR UPDATE`).Scan(&after); err != nil {
		return err
	}
	if now.Before(after) {
		return nil
	}
	for _, period := range completedReportPeriods(after, now) {
		_, err := tx.ExecContext(ctx, `INSERT INTO statistics_report_log (chat_id, period_kind, period_start, period_end)
			SELECT chat_id, $1, $2, $3 FROM (
				SELECT chat_id FROM user_settings UNION SELECT chat_id FROM homework UNION SELECT chat_id FROM calendar_events
			) recipients WHERE chat_id > 0
			ON CONFLICT DO NOTHING`, period.kind, period.start, period.end)
		if err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE report_scheduler SET scheduled_through=$1 WHERE id=TRUE`, now); err != nil {
		return err
	}
	return tx.Commit()
}

type reportDelivery struct {
	chatID int64
	reportPeriod
	message string
	attempt int
}

func (b *Bot) sendDueReports(ctx context.Context, now time.Time) {
	if err := b.scheduleReports(ctx, now); err != nil {
		log.Printf("schedule statistics reports: %v", err)
		return
	}
	rows, err := b.db.QueryContext(ctx, `WITH due AS (
		SELECT chat_id, period_kind, period_start FROM statistics_report_log
		WHERE status='pending' AND next_attempt_at <= $1 AND (locked_until IS NULL OR locked_until < $1)
		ORDER BY period_start, chat_id LIMIT 20 FOR UPDATE SKIP LOCKED
	) UPDATE statistics_report_log l SET attempts=l.attempts+1, locked_until=$1+interval '20 minutes'
	FROM due WHERE l.chat_id=due.chat_id AND l.period_kind=due.period_kind AND l.period_start=due.period_start
	RETURNING l.chat_id, l.period_kind, l.period_start, l.period_end, COALESCE(l.message,''), l.attempts`, now)
	if err != nil {
		log.Printf("claim statistics reports: %v", err)
		return
	}
	var jobs []reportDelivery
	for rows.Next() {
		var job reportDelivery
		if err := rows.Scan(&job.chatID, &job.kind, &job.start, &job.end, &job.message, &job.attempt); err != nil {
			log.Printf("scan statistics report: %v", err)
			continue
		}
		jobs = append(jobs, job)
	}
	if err := rows.Err(); err != nil {
		log.Printf("read statistics reports: %v", err)
	}
	rows.Close()
	for _, job := range jobs {
		if ctx.Err() != nil {
			return
		}
		if job.message == "" {
			job.message, err = b.buildStatisticsReport(ctx, job.chatID, job.reportPeriod)
			if err == nil {
				_, err = b.db.ExecContext(ctx, `UPDATE statistics_report_log SET message=$4 WHERE chat_id=$1 AND period_kind=$2 AND period_start=$3`, job.chatID, job.kind, job.start, job.message)
			}
			if err != nil {
				b.retryStatisticsReport(ctx, job, err)
				continue
			}
		}
		if err := b.sendMessage(ctx, job.chatID, job.message); err != nil {
			b.retryStatisticsReport(ctx, job, err)
			continue
		}
		if _, err := b.db.ExecContext(ctx, `UPDATE statistics_report_log SET status='sent', sent_at=now(), locked_until=NULL, last_error=NULL WHERE chat_id=$1 AND period_kind=$2 AND period_start=$3`, job.chatID, job.kind, job.start); err != nil {
			log.Printf("mark statistics report sent: %v", err)
		}
	}
}

func (b *Bot) retryStatisticsReport(ctx context.Context, job reportDelivery, cause error) {
	log.Printf("send statistics report to %d: %v", job.chatID, cause)
	if _, err := b.db.ExecContext(ctx, `UPDATE statistics_report_log SET locked_until=NULL,
		next_attempt_at=now()+make_interval(mins => LEAST(60, attempts*5)), last_error=left($4,500)
		WHERE chat_id=$1 AND period_kind=$2 AND period_start=$3`, job.chatID, job.kind, job.start, cause.Error()); err != nil {
		log.Printf("retry statistics report: %v", err)
	}
}

type reportCompletion struct {
	at     time.Time
	onTime bool
}

func (b *Bot) buildStatisticsReport(ctx context.Context, chatID int64, period reportPeriod) (string, error) {
	rows, err := b.db.QueryContext(ctx, `SELECT completed_at, on_time FROM (
		SELECT s.completed_at, (s.completed_at AT TIME ZONE $4)::date <= (COALESCE(s.completed_deadline,h.deadline) AT TIME ZONE $4)::date AS on_time
		FROM homework h JOIN homework_status s ON s.homework_id=h.id WHERE h.chat_id=$1 AND s.is_completed
		UNION ALL
		SELECT completed_at, completed_at <= COALESCE(completed_deadline,event_at) FROM calendar_events WHERE chat_id=$1 AND is_completed
	) completions WHERE completed_at >= $2 AND completed_at < $3 ORDER BY completed_at`, chatID, period.start, period.end, b.config.Timezone.String())
	if err != nil {
		return "", err
	}
	var items []reportCompletion
	for rows.Next() {
		var item reportCompletion
		if err := rows.Scan(&item.at, &item.onTime); err != nil {
			rows.Close()
			return "", err
		}
		items = append(items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return "", err
	}
	var language string
	if err := b.db.QueryRowContext(ctx, `SELECT COALESCE((SELECT language FROM user_settings WHERE chat_id=$1),'en')`, chatID).Scan(&language); err != nil {
		return "", err
	}
	period.start = period.start.In(b.config.Timezone)
	period.end = period.end.In(b.config.Timezone)
	return formatStatisticsReport(period, items, language), nil
}

func formatStatisticsReport(period reportPeriod, items []reportCompletion, language string) string {
	// weekly title, monthly title, total, on time, late, weekly breakdown
	labels := map[string][6]string{
		"ru": {"Итоги недели", "Итоги месяца", "Выполнено задач", "В срок", "С опозданием", "Выполнено по неделям"},
		"en": {"Weekly summary", "Monthly summary", "Tasks completed", "On time", "Completed late", "Completed by week"},
		"zh": {"每周总结", "每月总结", "完成任务", "按时完成", "逾期完成", "每周完成数"},
		"es": {"Resumen semanal", "Resumen mensual", "Tareas completadas", "A tiempo", "Con retraso", "Completadas por semana"},
		"ar": {"ملخص الأسبوع", "ملخص الشهر", "المهام المكتملة", "في الموعد", "متأخرة", "المكتمل حسب الأسبوع"},
		"hy": {"Շաբաթվա ամփոփում", "Ամսվա ամփոփում", "Կատարված առաջադրանքներ", "Ժամանակին", "Ուշացումով", "Կատարվածն ըստ շաբաթների"},
	}
	copy, ok := labels[language]
	if !ok {
		copy = labels["en"]
	}
	title := copy[0]
	if period.kind == "month" {
		title = copy[1]
	}
	onTime := 0
	for _, item := range items {
		if item.onTime {
			onTime++
		}
	}
	var out strings.Builder
	fmt.Fprintf(&out, "📊 %s\n%s — %s\n\n%s: %d\n%s: %d\n%s: %d", title, period.start.Format("02.01.2006"), period.end.AddDate(0, 0, -1).Format("02.01.2006"), copy[2], len(items), copy[3], onTime, copy[4], len(items)-onTime)
	if period.kind == "month" {
		fmt.Fprintf(&out, "\n\n%s:", copy[5])
		for start := period.start; start.Before(period.end); {
			end := start.AddDate(0, 0, 7-(int(start.Weekday())+6)%7)
			if end.After(period.end) {
				end = period.end
			}
			count := 0
			for _, item := range items {
				if !item.at.Before(start) && item.at.Before(end) {
					count++
				}
			}
			fmt.Fprintf(&out, "\n%s–%s: %d", start.Format("02.01"), end.AddDate(0, 0, -1).Format("02.01"), count)
			start = end
		}
	}
	return out.String()
}
