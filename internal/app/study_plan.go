package app

import (
	"fmt"
	"time"
)

type studyEvent struct {
	at     time.Time
	allDay bool
}

type studyWindow struct {
	start    time.Time
	duration time.Duration
}

// Events are stored as start times. Allow 90 minutes per event and a
// 15-minute buffer before the next one. Events must be ordered by start.
func studySlot(now, deadline time.Time, events []studyEvent) studyWindow {
	loc := now.Location()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	var best studyWindow
	for ; day.Before(deadline); day = day.AddDate(0, 0, 1) {
		start := time.Date(day.Year(), day.Month(), day.Day(), 9, 0, 0, 0, loc)
		end := time.Date(day.Year(), day.Month(), day.Day(), 21, 0, 0, 0, loc)
		if start.Before(now.Add(15 * time.Minute)) {
			start = now.Add(15 * time.Minute)
		}
		nextDay := day.AddDate(0, 0, 1)
		var available studyWindow
		for _, event := range events {
			if event.at.Before(day) || !event.at.Before(nextDay) {
				continue
			}
			if event.allDay {
				start = end
				available = studyWindow{}
				break
			}
			gap := event.at.Add(-15 * time.Minute)
			if gap.After(end) {
				gap = end
			}
			if duration := min(gap.Sub(start), 90*time.Minute); duration > available.duration {
				available = studyWindow{start, duration}
			}
			if after := event.at.Add(90 * time.Minute); after.After(start) {
				start = after
			}
		}
		if gap := min(end.Sub(start), 90*time.Minute); gap > available.duration {
			available = studyWindow{start, gap}
		}
		if available.duration > best.duration {
			best = available
		}
		if best.duration >= 90*time.Minute {
			return best
		}
	}
	if best.duration < 30*time.Minute {
		return studyWindow{}
	}
	return best
}

func studyMessage(task homework, slot studyWindow, lang botLanguage) string {
	title := task.Title
	if task.Subject != "" {
		title = task.Subject + " — " + title
	}
	end := slot.start.Add(slot.duration)
	return fmt.Sprintf(lang.pick(
		"📚 Предлагаю сегодня с %s до %s заняться заданием «%s».\n\nСдать до %s. В календаре на это время нет событий, поэтому можно начать заранее и оставить время на доработку.",
		"📚 From %s to %s today, try working on “%s”.\n\nIt’s due on %s. Your calendar is clear then, so you can start early and leave time for revisions."),
		slot.start.Format("15:04"), end.Format("15:04"), title, task.Deadline.Format("02.01"))
}
