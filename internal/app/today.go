package app

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const todayCommand = "tasks"

type todayStrings struct{ heading, empty string }

var todayLanguages = map[string]todayStrings{
	"en": {"Today’s tasks", "No tasks today."},
	"ru": {"Задачи на сегодня", "На сегодня задач нет."},
	"es": {"Tareas de hoy", "No hay tareas para hoy."},
	"zh": {"今天的任务", "今天没有任务。"},
	"hy": {"Այսօրվա առաջադրանքները", "Այսօր առաջադրանքներ չկան։"},
	"ar": {"مهام اليوم", "لا توجد مهام اليوم."},
}

func todayCopy(language string) todayStrings {
	if c, ok := todayLanguages[language]; ok {
		return c
	}
	return todayLanguages["en"]
}
func (b *Bot) sendTodayTasks(ctx context.Context, chat int64, lang botLanguage) error {
	now := time.Now().In(b.config.Timezone)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	rows, err := b.db.QueryContext(ctx, `SELECT h.title,h.deadline,true,COALESCE(s.is_completed,false) FROM homework h LEFT JOIN homework_status s ON s.homework_id=h.id WHERE h.chat_id=$1 AND h.deadline >= $2 AND h.deadline < $3 UNION ALL SELECT title,event_at,all_day,is_completed FROM calendar_events WHERE chat_id=$1 AND event_at >= $2 AND event_at < $3 ORDER BY 3 DESC,2,1`, chat, start, start.AddDate(0, 0, 1))
	if err != nil {
		return err
	}
	defer rows.Close()
	copy := todayCopy(string(lang))
	var lines []string
	for rows.Next() {
		var title string
		var at time.Time
		var allDay, done bool
		if err := rows.Scan(&title, &at, &allDay, &done); err != nil {
			return err
		}
		mark := "▫️"
		if done {
			mark = "✅"
		}
		if !allDay {
			title = at.In(now.Location()).Format("15:04") + " " + title
		}
		lines = append(lines, fmt.Sprintf("%s %s", mark, title))
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(lines) == 0 {
		return b.sendMessage(ctx, chat, copy.empty)
	}
	message := copy.heading + "\n" + strings.Join(lines, "\n")
	for len(message) > 4000 {
		end := 4000
		for !utf8.RuneStart(message[end]) {
			end--
		}
		if i := strings.LastIndexByte(message[:end], '\n'); i > 0 {
			end = i + 1
		}
		if err := b.sendMessage(ctx, chat, message[:end]); err != nil {
			return err
		}
		message = message[end:]
	}
	return b.sendMessage(ctx, chat, message)
}
