package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type draftCallback struct {
	ID      string
	Data    string
	Message *Message
	From    struct {
		ID           int64
		LanguageCode string `json:"language_code"`
	}
}

type taskFields struct{ Title, Date, Time, Reminder string }

var weekdayNames = map[string]time.Weekday{
	"понедельник": time.Monday, "вторник": time.Tuesday, "среду": time.Wednesday,
	"четверг": time.Thursday, "пятницу": time.Friday, "субботу": time.Saturday, "воскресенье": time.Sunday,
}

const draftClock = `([0-9]{1,2}(?::[0-9]{2})?)`

var weekdayDeadline = regexp.MustCompile(`(?i)^во?\s+(\p{L}+)\s+(?:(?:нужно|надо)\s+)?([^,;.!?\n]+?)\s+до\s+` + draftClock + `(?:(?:\s*,\s*|\s+)напомни\s+в\s+` + draftClock + `)?[.!]?$`)

func parseWeekdayDeadline(text string, now time.Time) (taskFields, bool) {
	m := weekdayDeadline.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return taskFields{}, false
	}
	day, ok := weekdayNames[strings.ToLower(m[1])]
	if !ok {
		return taskFields{}, false
	}
	clock := func(s string) string {
		if !strings.Contains(s, ":") {
			s += ":00"
		}
		if len(s) == 4 {
			s = "0" + s
		}
		return s
	}
	date := now.AddDate(0, 0, (int(day-now.Weekday())+7)%7)
	eventTime := clock(m[3])
	if day == now.Weekday() && eventTime < now.Format("15:04") {
		date = date.AddDate(0, 0, 7)
	}
	f := taskFields{Title: strings.TrimSpace(m[2]), Date: date.Format("2006-01-02"), Time: eventTime}
	if m[4] != "" {
		f.Reminder = f.Date + "T" + clock(m[4])
	}
	return f, true
}

func (b *Bot) previewTask(ctx context.Context, msg *Message, lang botLanguage) error {
	chat := msg.Chat.ID
	allowed, _, err := b.limiter.Allow(ctx, fmt.Sprintf("telegram:task:%d", chat), 10, 10*time.Minute)
	if err != nil {
		return err
	}
	if !allowed {
		return b.sendMessage(ctx, chat, lang.pick("Слишком много запросов. Попробуйте позже.", "Too many requests. Try again later."))
	}
	now := time.Now().In(b.config.Timezone)
	fields, parsed := parseWeekdayDeadline(msg.Text, now)
	if !parsed {
		key := os.Getenv("GROQ_API_KEY")
		if key == "" {
			return b.sendMessage(ctx, chat, lang.pick("Разбор свободного текста пока не настроен. Можно добавить задачу через календарь или по образцу:\n", "Free-text entry is unavailable. Use the calendar or send a task like this:\n")+lang.pick(formatExample, englishExample))
		}
		fields, err = b.parseTaskWithGroq(ctx, msg.Text, key, now)
		if err != nil {
			return err
		}
	}
	return b.sendDraftPreview(ctx, msg, fields, now, lang)
}

func (b *Bot) parseTaskWithGroq(ctx context.Context, text, key string, now time.Time) (taskFields, error) {
	model := os.Getenv("GROQ_MODEL")
	if model == "" {
		model = "openai/gpt-oss-20b"
	}
	prompt := "Extract one calendar task. Current local time: " + now.Format("Monday 2006-01-02 15:04 MST") + ". Return JSON string fields title (original language), date (YYYY-MM-DD), time (HH:MM or empty if absent), reminder (YYYY-MM-DDTHH:MM or empty). Resolve weekdays to nearest upcoming occurrence. Distinguish event time from reminder time. Do not invent dates, times or reminders. For ambiguous, unrelated or multiple tasks return {}."
	prompt += " Keep only the action and its object in the title. Remove scheduling and reminder instructions."
	body, err := json.Marshal(map[string]any{"model": model, "response_format": map[string]string{"type": "json_object"}, "messages": []map[string]string{{"role": "system", "content": prompt}, {"role": "user", "content": text}}})
	if err != nil {
		return taskFields{}, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return taskFields{}, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.client.Do(req)
	if err != nil {
		return taskFields{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return taskFields{}, fmt.Errorf("task parser HTTP %d", resp.StatusCode)
	}
	var answer struct {
		Choices []struct{ Message struct{ Content string } }
	}
	if err = json.NewDecoder(resp.Body).Decode(&answer); err != nil {
		return taskFields{}, err
	}
	var fields taskFields
	if len(answer.Choices) == 0 || json.Unmarshal([]byte(answer.Choices[0].Message.Content), &fields) != nil {
		return taskFields{}, fmt.Errorf("invalid task parser response")
	}
	return fields, nil
}

func (b *Bot) sendDraftPreview(ctx context.Context, msg *Message, fields taskFields, now time.Time, lang botLanguage) error {
	chat := msg.Chat.ID
	at, reminder, allDay, ok := fields.resolve(now)
	if !ok {
		return b.sendMessage(ctx, chat, lang.pick("Уточните задачу и дату одним сообщением. Если нужно напоминание, укажите, когда его прислать.", "Send the task and date in one message. If you want a reminder, include when to send it."))
	}
	_, err := b.db.ExecContext(ctx, `INSERT INTO telegram_task_drafts(chat_id,message_id,title,event_at,reminder_at,all_day) VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT(chat_id,message_id) DO UPDATE SET title=excluded.title,event_at=excluded.event_at,reminder_at=excluded.reminder_at,all_day=excluded.all_day`, chat, msg.MessageID, fields.Title, at, reminder, allDay)
	if err != nil {
		return err
	}
	date := at.Format("02.01.2006 15:04")
	if allDay {
		date = at.Format("02.01.2006") + lang.pick(" · весь день", " · all day")
	}
	remind := lang.pick("Без напоминания", "No reminder")
	if reminder != nil {
		remind = lang.pick("Напомнить ", "Remind me on ") + reminder.Format(lang.pick("02.01.2006 в 15:04", "Jan 2, 2006 at 15:04"))
	}
	markup := fmt.Sprintf(`{"inline_keyboard":[[{"text":"%s","callback_data":"create:%d"},{"text":"%s","callback_data":"edit:%d"}]]}`, lang.pick("Создать", "Create"), msg.MessageID, lang.pick("Изменить", "Edit"), msg.MessageID)
	return b.sendKeyboard(ctx, chat, fields.Title+"\n"+date+"\n"+remind+"\n"+now.Location().String(), markup)
}

func (f taskFields) resolve(now time.Time) (time.Time, *time.Time, bool, bool) {
	allDay := f.Time == ""
	if allDay {
		f.Time = "23:59"
	}
	at, e := parseEventReminder(f.Date+"T"+f.Time, now.Location())
	r, re := parseEventReminder(f.Reminder, now.Location())
	if e != nil || re != nil || strings.TrimSpace(f.Title) == "" || len(f.Title) > 300 || at.Before(now) || (r != nil && (r.Before(now) || r.After(*at))) {
		return time.Time{}, nil, false, false
	}
	return *at, r, allDay, true
}

func (b *Bot) handleDraftButton(ctx context.Context, q *draftCallback) error {
	if q.Message == nil || q.Message.Chat.Type != "private" || q.Message.Chat.ID != q.From.ID {
		return nil
	}
	action, raw, ok := strings.Cut(q.Data, ":")
	id, err := strconv.ParseInt(raw, 10, 64)
	if !ok || err != nil || (action != "create" && action != "edit") {
		return nil
	}
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/answerCallbackQuery", b.config.TelegramBotToken)
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(url.Values{"callback_query_id": {q.ID}}.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if resp, e := b.client.Do(req); e == nil {
		resp.Body.Close()
	}
	chat := q.From.ID
	lang := b.chatLanguage(ctx, chat, q.From.LanguageCode)
	query := `DELETE FROM telegram_task_drafts WHERE chat_id=$1 AND message_id=$2`
	reply := lang.pick("Пришлите задачу ещё раз с исправлениями.", "Send the task again with your changes.")
	if action == "create" {
		query = `WITH draft AS (DELETE FROM telegram_task_drafts WHERE chat_id=$1 AND message_id=$2 AND event_at>=now() AND (reminder_at IS NULL OR reminder_at>=now()) RETURNING *) INSERT INTO calendar_events(chat_id,title,event_at,reminder_at,all_day) SELECT chat_id,title,event_at,reminder_at,all_day FROM draft`
		reply = lang.pick("Задача добавлена в календарь.", "Task added to the calendar.")
	}
	result, err := b.db.ExecContext(ctx, query, chat, id)
	if err != nil {
		return b.sendMessage(ctx, chat, lang.pick("Не удалось обработать черновик. Попробуйте ещё раз.", "Could not process the draft. Please try again."))
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		reply = lang.pick("Карточка уже обработана или устарела. Чтобы создать новую, пришлите задачу ещё раз.", "This draft was already processed or has expired. Send the task again to create a new draft.")
	}
	return b.sendMessage(ctx, chat, reply)
}
