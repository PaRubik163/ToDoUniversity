package app

import (
	"context"
	"log"
	"time"
)

func (b *Bot) sendStudySuggestions(ctx context.Context, now time.Time) {
	// Recheck after a restart or a failed delivery, including calendar edits.
	if now.Minute()%5 != 0 || now.Hour() < 9 || now.Hour() >= 21 {
		return
	}
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	today := day.Format("2006-01-02")
	rows, err := b.db.QueryContext(ctx, `
		SELECT h.chat_id, COALESCE(s.language, 'en'), h.id, h.subject, h.title, h.deadline
		FROM homework h
		LEFT JOIN homework_status hs ON hs.homework_id = h.id
		LEFT JOIN user_settings s ON s.chat_id = h.chat_id
		WHERE h.chat_id > 0 AND NOT COALESCE(hs.is_completed, FALSE)
		  AND h.deadline >= $1 AND h.deadline < $2
		  AND (SELECT min(t) FROM unnest(COALESCE(s.reminder_times, ARRAY['09:00'::time])) AS t) <= $3::time
		  AND NOT EXISTS (
			SELECT 1 FROM study_suggestions p
			WHERE (p.homework_id = h.id AND p.deadline = h.deadline AND p.sent_at IS NOT NULL)
			   OR (p.chat_id = h.chat_id AND p.suggestion_date = $4
			       AND (p.sent_at IS NOT NULL OR p.locked_until > $5))
		  )
		ORDER BY h.chat_id, CASE h.priority WHEN 'high' THEN 0 WHEN 'medium' THEN 1 ELSE 2 END,
			h.deadline, h.position, h.id`,
		day.AddDate(0, 0, 1), day.AddDate(0, 0, 8), now.Format("15:04"), today, now)
	if err != nil {
		log.Printf("study candidates: %v", err)
		return
	}
	defer rows.Close()
	type candidate struct {
		task homework
		lang botLanguage
	}
	tasks := make(map[int64][]candidate)
	for rows.Next() {
		var chatID int64
		var item candidate
		t := &item.task
		if err := rows.Scan(&chatID, &item.lang, &t.ID, &t.Subject, &t.Title, &t.Deadline); err != nil {
			log.Printf("study candidate: %v", err)
			return
		}
		t.Deadline = t.Deadline.In(now.Location())
		tasks[chatID] = append(tasks[chatID], item)
	}
	if err := rows.Err(); err != nil {
		log.Printf("study candidates: %v", err)
		return
	}
	for chatID, items := range tasks {
		events, err := b.studyEvents(ctx, chatID, day)
		if err != nil {
			log.Printf("study calendar: %v", err)
			continue
		}
		for _, item := range items {
			slot := studySlot(now, item.task.Deadline, events)
			if slot.start.IsZero() || !slot.start.Before(day.AddDate(0, 0, 1)) {
				continue
			}
			if err := b.deliverStudySuggestion(ctx, chatID, now, item.task, slot, item.lang); err != nil {
				log.Printf("study suggestion: %v", err)
			}
			break
		}
	}
}

func (b *Bot) studyEvents(ctx context.Context, chatID int64, start time.Time) ([]studyEvent, error) {
	rows, err := b.db.QueryContext(ctx, `
		SELECT event_at, all_day FROM calendar_events
		WHERE chat_id=$1 AND NOT is_completed AND event_at >= $2 AND event_at < $3
		ORDER BY event_at`, chatID, start, start.AddDate(0, 0, 7))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []studyEvent
	for rows.Next() {
		var event studyEvent
		if err := rows.Scan(&event.at, &event.allDay); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

func (b *Bot) deliverStudySuggestion(ctx context.Context, chatID int64, now time.Time, task homework, slot studyWindow, lang botLanguage) error {
	// A failed attempt can be reclaimed after the lease expires.
	result, err := b.db.ExecContext(ctx, `
		INSERT INTO study_suggestions (homework_id, deadline, chat_id, suggestion_date, locked_until)
		SELECT id, deadline, chat_id, $4::date, $5 FROM homework
		WHERE id=$1 AND deadline=$2 AND chat_id=$3
		  AND NOT EXISTS (SELECT 1 FROM homework_status WHERE homework_id=$1 AND is_completed)
		  AND NOT EXISTS (SELECT 1 FROM study_suggestions WHERE homework_id=$1 AND deadline=$2 AND sent_at IS NOT NULL)
		ON CONFLICT (chat_id, suggestion_date) DO UPDATE SET
			homework_id=EXCLUDED.homework_id, deadline=EXCLUDED.deadline, locked_until=EXCLUDED.locked_until
		WHERE study_suggestions.sent_at IS NULL AND study_suggestions.locked_until <= $6`,
		task.ID, task.Deadline, chatID, now.Format("2006-01-02"), now.Add(15*time.Minute), now)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil || count == 0 {
		return err
	}
	if err := b.sendMessage(ctx, chatID, studyMessage(task, slot, lang)); err != nil {
		return err
	}
	_, err = b.db.ExecContext(ctx, `UPDATE study_suggestions SET sent_at=now() WHERE homework_id=$1 AND deadline=$2 AND suggestion_date=$3`, task.ID, task.Deadline, now.Format("2006-01-02"))
	return err
}
