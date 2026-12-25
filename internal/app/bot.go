package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"homework-reminder-bot/internal/assistant"
	"homework-reminder-bot/internal/config"
	"homework-reminder-bot/internal/domain"
	"homework-reminder-bot/internal/ratelimit"
	"homework-reminder-bot/internal/repository/postgres"
	"homework-reminder-bot/internal/service"
)

const pollTimeout = 25 * time.Second

type Bot struct {
	assistant *assistant.Service
	provider  assistant.AIProvider
	config    config.Config
	db        *sql.DB
	client    *http.Client
	limiter   ratelimit.Limiter
}

type updateResponse struct {
	OK     bool     `json:"ok"`
	Result []Update `json:"result"`
}

type Update struct {
	Callback *draftCallback `json:"callback_query"`
	UpdateID int64          `json:"update_id"`
	Message  *Message       `json:"message"`
}

type Message struct {
	MessageID int64 `json:"message_id"`
	Chat      struct {
		ID   int64  `json:"id"`
		Type string `json:"type"`
	} `json:"chat"`
	From struct {
		ID           int64  `json:"id"`
		LanguageCode string `json:"language_code"`
	} `json:"from"`
	Text string `json:"text"`
}

type homework = domain.Homework

// New constructs the Telegram bot and its HTTP application services.
func New(appConfig config.Config, db *sql.DB, limiter ratelimit.Limiter) *Bot {
	provider := assistant.NewGroq(db, appConfig)
	return &Bot{
		assistant: assistant.New(db, appConfig, provider),
		provider:  provider,
		config:    appConfig,
		db:        db,
		client:    &http.Client{Timeout: pollTimeout + 10*time.Second},
		limiter:   limiter,
	}
}

// Run starts background reminders, the Mini App server, and Telegram polling.
func (b *Bot) Run(ctx context.Context) error {
	if b.config.MiniAppURL != "" {
		if err := b.setMenuButton(ctx); err != nil {
			log.Print("set menu button failed")
		}
	} else {
		log.Println("MINI_APP_URL not set: skipping Telegram menu button, mini app will only be reachable directly by URL")
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	type workerResult struct {
		name string
		err  error
	}
	results := make(chan workerResult, 4)
	go func() {
		b.assistant.Run(runCtx, b.notifyAssistant)
		results <- workerResult{name: "assistant"}
	}()
	go func() {
		b.reminderLoop(runCtx)
		results <- workerResult{name: "reminders"}
	}()
	go func() { results <- workerResult{name: "web server", err: b.startWebServer(runCtx, ":"+b.config.Port)} }()
	go func() { results <- workerResult{name: "telegram polling", err: b.poll(runCtx)} }()

	log.Println("bot is running")
	parentDone := ctx.Done()
	completed := 0
	var runErr error
	for completed < 4 {
		select {
		case <-parentDone:
			parentDone = nil
			cancel()
		case result := <-results:
			completed++
			if result.err != nil && !errors.Is(result.err, context.Canceled) && runErr == nil {
				runErr = fmt.Errorf("%s: %w", result.name, result.err)
			}
			if result.err != nil || ctx.Err() == nil {
				cancel()
			}
		}
	}
	b.client.CloseIdleConnections()
	if ctx.Err() != nil {
		return nil
	}
	return runErr
}

func (b *Bot) poll(ctx context.Context) error {
	var offset int64
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		updates, err := b.getUpdates(ctx, offset)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			log.Print("getUpdates failed")
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(3 * time.Second):
			}
			continue
		}
		for _, update := range updates {
			offset = update.UpdateID + 1
			if update.Callback != nil {
				if err := b.handleDraftButton(ctx, update.Callback); err != nil {
					log.Print("callback failed")
				}
				continue
			}
			if update.Message == nil || strings.TrimSpace(update.Message.Text) == "" {
				continue
			}
			if err := b.handleMessage(ctx, update.Message); err != nil {
				log.Print("handle message failed")
				_ = b.sendMessage(ctx, update.Message.Chat.ID, b.chatLanguage(ctx, update.Message.Chat.ID, update.Message.From.LanguageCode).pick("Не получилось обработать сообщение. Попробуйте ещё раз.", "I couldn't process that message. Please try again."))
			}
		}
	}
}

func (b *Bot) getUpdates(ctx context.Context, offset int64) ([]Update, error) {
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates", b.config.TelegramBotToken)
	form := url.Values{"timeout": {"25"}, "offset": {fmt.Sprint(offset)}, "allowed_updates": {`["message","callback_query"]`}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := b.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result updateResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if !result.OK {
		return nil, errors.New("telegram returned an error")
	}
	return result.Result, nil
}

func (b *Bot) handleMessage(ctx context.Context, msg *Message) error {
	lang := b.chatLanguage(ctx, msg.Chat.ID, msg.From.LanguageCode)
	text := strings.TrimSpace(msg.Text)
	if msg.Chat.Type == "private" && msg.Chat.ID == msg.From.ID && strings.HasPrefix(text, "/") {
		if handled, err := b.assistantCommand(ctx, msg, lang); handled {
			return err
		}
	}
	switch {
	case text == "/start":
		if _, err := b.db.ExecContext(ctx, `INSERT INTO user_settings (chat_id, language) VALUES ($1, $2) ON CONFLICT (chat_id) DO NOTHING`, msg.Chat.ID, normalizedLanguage(msg.From.LanguageCode)); err != nil {
			log.Printf("save Telegram language: %v", err)
		}
		welcome, button := startCopy(string(lang))
		if b.config.MiniAppURL != "" {
			if err := b.sendWebAppButton(ctx, msg.Chat.ID, welcome, button, b.config.MiniAppURL); err == nil {
				return nil
			} else {
				log.Print("send web app button failed")
			}
		}
		return b.sendMessage(ctx, msg.Chat.ID, welcome)
	case text == "/help":
		helpText := lang.pick(helpText, englishHelp) + "\n\n" + assistantHelp(lang)
		if b.config.MiniAppURL != "" {
			_, button := startCopy(string(lang))
			err := b.sendWebAppButton(ctx, msg.Chat.ID, helpText, button, b.config.MiniAppURL)
			if err == nil {
				return nil
			}
			log.Print("send web app button failed")
		}
		return b.sendMessage(ctx, msg.Chat.ID, helpText)
	case strings.HasPrefix(text, "/link"):
		parts := strings.Fields(text)
		if msg.Chat.Type != "private" || msg.From.ID <= 0 || len(parts) != 2 {
			return b.sendMessage(ctx, msg.Chat.ID, lang.pick("Для привязки отправьте боту в личном чате: /link КОД", "Send /link CODE to the bot in a private chat to link your account."))
		}
		allowed, retryAfter, err := b.limiter.Allow(ctx, "telegram:link:user:"+strconv.FormatInt(msg.From.ID, 10), 5, 10*time.Minute)
		if err != nil {
			log.Printf("Telegram link rate limit unavailable: %v", err)
			return b.sendMessage(ctx, msg.Chat.ID, lang.pick("Сервис временно недоступен. Попробуйте позже.", "The service is temporarily unavailable. Please try again later."))
		}
		if !allowed {
			seconds := int(retryAfter.Round(time.Second).Seconds())
			return b.sendMessage(ctx, msg.Chat.ID, fmt.Sprintf(lang.pick("Слишком много попыток. Попробуйте через %d секунд.", "Too many attempts. Try again in %d seconds."), seconds))
		}
		linker := service.NewAuthService(postgres.NewAuthRepository(b.db), b.config.JWTSecret)
		if err := linker.LinkTelegramAccount(ctx, parts[1], msg.From.ID); err != nil {
			return b.sendMessage(ctx, msg.Chat.ID, lang.pick("Код привязки недействителен или истёк. Создайте новый на сайте.", "This link code is invalid or has expired. Get a new code on the website."))
		}
		return b.sendMessage(ctx, msg.Chat.ID, lang.pick("Аккаунты связаны. Обновите страницу сайта — там появятся ваши прежние задачи Telegram.", "Accounts linked. Refresh the website to see your existing Telegram tasks."))
	case text == "/list" || text == "Список":
		return b.sendHomeworkList(ctx, lang, msg.Chat.ID)
	case strings.HasPrefix(text, "/delete") || strings.HasPrefix(text, "Удалить"):
		return b.deleteHomework(ctx, lang, msg.Chat.ID, text)
	case strings.HasPrefix(text, "/edit"):
		return b.editHomeworkText(ctx, lang, msg.Chat.ID, text)
	case strings.HasPrefix(text, "/remindtime"):
		return b.setReminderTimeText(ctx, lang, msg.Chat.ID, text)
	case strings.Contains(strings.ToLower(text), "предмет:") || strings.Contains(strings.ToLower(text), "subject:"):
		subject, title, deadline, err := parseHomework(text, b.config.Timezone, time.Now().In(b.config.Timezone))
		if err != nil {
			return b.sendMessage(ctx, msg.Chat.ID, lang.pick("Не удалось прочитать задание: "+err.Error()+"\n\n"+formatExample, "Check the task fields and deadline.\n\n"+englishExample))
		}
		var id int64
		err = b.db.QueryRowContext(ctx, `
			WITH new_homework AS (
				INSERT INTO homework (chat_id, subject, title, deadline)
				VALUES ($1, $2, $3, $4)
				RETURNING id
			)
			INSERT INTO homework_status (homework_id, is_completed)
			SELECT id, FALSE FROM new_homework
			RETURNING homework_id`, msg.Chat.ID, subject, title, deadline).Scan(&id)
		if err != nil {
			return err
		}
		return b.sendMessage(ctx, msg.Chat.ID, fmt.Sprintf(lang.pick("Записала задание №%d. Напомню за 7 дней до дедлайна и далее каждый день.", "Task #%d saved. Reminders start seven days before the deadline."), id))
	default:
		if msg.Chat.Type == "private" && !strings.HasPrefix(text, "/") {
			return b.previewTask(ctx, msg, lang)
		}
		return b.sendMessage(ctx, msg.Chat.ID, lang.pick("Я понимаю добавление задания, /list, /edit, /delete и /remindtime.\n\n", "Send a task or use /list, /edit, /delete or /remindtime.\n\n")+lang.pick(formatExample, englishExample))
	}
}

// startCopy uses Telegram's language_code from the /start update. initData is
// only available after the user has opened the Mini App.
func startCopy(languageCode string) (message, button string) {
	language := normalizedLanguage(languageCode)
	switch language {
	case "ru":
		return "Добавьте задачу и выберите время напоминания — бот поможет ничего не забыть. Чтобы начать, нажмите кнопку ниже.", "Открыть приложение"
	case "en":
		return "Add a task, choose when you’d like to be reminded, and the bot will help you stay on top of it. Tap the button below to get started.", "Open app"
	case "zh":
		return "添加任务并选择提醒时间，机器人会帮你及时记住每件事。点击下方按钮开始使用。", "打开应用"
	case "es":
		return "Añade una tarea y elige cuándo quieres recibir un recordatorio. El bot te ayudará a tenerlo todo bajo control. Pulsa el botón para empezar.", "Abrir la app"
	case "ar":
		return "أضف مهمة واختر موعد التذكير، وسيساعدك البوت على متابعة كل ما عليك إنجازه. اضغط الزر أدناه للبدء.", "فتح التطبيق"
	case "hy":
		return "Ավելացրեք առաջադրանք և ընտրեք հիշեցման ժամը․ բոտը կօգնի ձեզ ամեն ինչ ժամանակին հիշել։ Սկսելու համար սեղմեք ներքևի կոճակը։", "Բացել հավելվածը"
	default:
		return "Add a task, choose when you’d like to be reminded, and the bot will help you stay on top of it. Tap the button below to get started.", "Open app"
	}
}

func normalizedLanguage(languageCode string) string {
	language := strings.ToLower(strings.TrimSpace(languageCode))
	if i := strings.IndexAny(language, "-_"); i >= 0 {
		language = language[:i]
	}
	if validLanguage(language) {
		return language
	}
	return "en"
}

func (b *Bot) deleteHomework(ctx context.Context, lang botLanguage, chatID int64, text string) error {
	parts := strings.Fields(text)
	if len(parts) != 2 {
		return b.sendMessage(ctx, chatID, lang.pick("Укажите номер задания, например: /delete 3", "Enter a task number, for example /delete 3."))
	}
	var id int64
	if _, err := fmt.Sscan(parts[1], &id); err != nil || id < 1 {
		return b.sendMessage(ctx, chatID, lang.pick("Номер задания должен быть числом: /delete 3", "Use a numeric task ID, for example /delete 3."))
	}
	result, err := b.db.ExecContext(ctx, "DELETE FROM homework WHERE id = $1 AND chat_id = $2", id, chatID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return b.sendMessage(ctx, chatID, lang.pick("Задание с таким номером не найдено.", "No task found with that number."))
	}
	return b.sendMessage(ctx, chatID, lang.pick("Задание удалено ✅", "Task deleted ✅"))
}

func (b *Bot) editHomeworkText(ctx context.Context, lang botLanguage, chatID int64, text string) error {
	lines := strings.SplitN(text, "\n", 2)
	header := strings.Fields(lines[0])
	if len(header) != 2 {
		return b.sendMessage(ctx, chatID, lang.pick("Формат: /edit НОМЕР, затем поля как при создании.\n\n", "Send /edit NUMBER followed by the task fields.\n\n")+lang.pick(editExample, englishEditExample))
	}
	id, err := strconv.ParseInt(header[1], 10, 64)
	if err != nil || id < 1 {
		return b.sendMessage(ctx, chatID, lang.pick("Номер задания должен быть числом: /edit 3", "Use a numeric task ID, for example /edit 3."))
	}
	if len(lines) < 2 {
		return b.sendMessage(ctx, chatID, lang.pick("Не хватает полей после номера.\n\n", "Add the task fields after the number.\n\n")+lang.pick(editExample, englishEditExample))
	}
	subject, title, deadline, err := parseHomework(lines[1], b.config.Timezone, time.Now().In(b.config.Timezone))
	if err != nil {
		return b.sendMessage(ctx, chatID, lang.pick("Не удалось прочитать задание: "+err.Error()+"\n\n"+editExample, "Check the task fields and deadline.\n\n"+englishEditExample))
	}
	result, err := b.db.ExecContext(ctx, `UPDATE homework SET subject = $1, title = $2, deadline = $3 WHERE id = $4 AND chat_id = $5`, subject, title, deadline, id, chatID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return b.sendMessage(ctx, chatID, lang.pick("Задание с таким номером не найдено.", "No task found with that number."))
	}
	return b.sendMessage(ctx, chatID, fmt.Sprintf(lang.pick("Задание №%d обновлено ✅", "Task #%d updated ✅"), id))
}

func (b *Bot) setReminderTimeText(ctx context.Context, lang botLanguage, chatID int64, text string) error {
	parts := strings.Fields(text)
	if len(parts) != 2 {
		return b.sendMessage(ctx, chatID, lang.pick("Формат: /remindtime ЧЧ:ММ, например /remindtime 19:00", "Use /remindtime HH:MM, for example /remindtime 19:00."))
	}
	hour, minute, err := parseClockTime(parts[1])
	if err != nil {
		return b.sendMessage(ctx, chatID, lang.pick("Не удалось прочитать время: "+err.Error()+"\n\nФормат: /remindtime 19:00", "Enter a 24-hour time, for example /remindtime 19:00."))
	}
	if err := b.setReminderTime(ctx, chatID, hour, minute); err != nil {
		return err
	}
	return b.sendMessage(ctx, chatID, fmt.Sprintf(lang.pick("Готово, буду напоминать каждый день в %02d:%02d.", "Daily reminder time set to %02d:%02d."), hour, minute))
}

func (b *Bot) setReminderTime(ctx context.Context, chatID int64, hour, minute int) error {
	_, err := b.db.ExecContext(ctx, `
		INSERT INTO user_settings (chat_id, reminder_hour, reminder_minute, reminder_times, updated_at)
		VALUES ($1, $2, $3, ARRAY[make_time($2, $3, 0)], now())
		ON CONFLICT (chat_id) DO UPDATE SET reminder_hour = $2, reminder_minute = $3,
			reminder_times = ARRAY[make_time($2, $3, 0)], updated_at = now()`,
		chatID, hour, minute)
	return err
}

// parseClockTime accepts "19:00" or "9:00" and returns hour/minute in 0-23 / 0-59.
func parseClockTime(value string) (hour, minute int, err error) {
	parsed, err := time.Parse("15:04", strings.TrimSpace(value))
	if err != nil {
		return 0, 0, errors.New("используйте формат ЧЧ:ММ, например 19:00")
	}
	return parsed.Hour(), parsed.Minute(), nil
}

func (b *Bot) sendHomeworkList(ctx context.Context, lang botLanguage, chatID int64) error {
	rows, err := b.db.QueryContext(ctx, `
		SELECT h.id, h.subject, h.title, h.deadline
		FROM homework h
		LEFT JOIN homework_status s ON s.homework_id = h.id
		WHERE h.chat_id = $1 AND COALESCE(s.is_completed, FALSE) = FALSE
		ORDER BY h.deadline ASC, h.id ASC`, chatID)
	if err != nil {
		return err
	}
	defer rows.Close()
	var items []homework
	for rows.Next() {
		var item homework
		if err := rows.Scan(&item.ID, &item.Subject, &item.Title, &item.Deadline); err != nil {
			return err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(items) == 0 {
		return b.sendMessage(ctx, chatID, lang.pick("Список заданий пуст.", "Your task list is empty."))
	}

	now := time.Now().In(b.config.Timezone)
	var out strings.Builder
	out.WriteString(lang.pick("Задания по приоритету (ближайший дедлайн — выше):\n", "Tasks by deadline, earliest first:\n"))
	for i, item := range items {
		deadline := item.Deadline.In(b.config.Timezone)
		days := domain.CalendarDays(now, deadline, b.config.Timezone)
		status := fmt.Sprintf(lang.pick("осталось %d дн.", "days remaining: %d"), days)
		if days < 0 {
			status = fmt.Sprintf(lang.pick("просрочено на %d дн.", "days overdue: %d"), -days)
		}
		if days == 0 {
			status = lang.pick("срок сегодня", "due today")
		}
		fmt.Fprintf(&out, lang.pick("\n%d. №%d — %s\n%s\nДедлайн: %s (%s)", "\n%d. #%d — %s\n%s\nDeadline: %s (%s)"), i+1, item.ID, item.Subject, item.Title, deadline.Format("02.01.2006"), status)
	}
	return b.sendMessage(ctx, chatID, out.String())
}

func (b *Bot) reminderLoop(ctx context.Context) {
	// Tick once per minute, aligned to the start of the minute, and check which
	// chats have their configured reminder time (default 09:00) right now.
	b.generateDueScheduleEvents(ctx, time.Now().In(b.config.Timezone))
	b.sendDueReports(ctx, time.Now().In(b.config.Timezone))
	now := time.Now()
	timer := time.NewTimer(time.Until(now.Truncate(time.Minute).Add(time.Minute)))
	for {
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			local := time.Now().In(b.config.Timezone)
			b.generateDueScheduleEvents(ctx, local)
			b.sendDueReminders(ctx, local.Hour(), local.Minute())
			b.sendDueEventReminders(ctx, local)
			b.sendDueReports(ctx, local)
			timer.Reset(time.Minute)
		}
	}
}

func (b *Bot) sendDueEventReminders(ctx context.Context, now time.Time) {
	rows, err := b.db.QueryContext(ctx, `
		SELECT e.id, e.chat_id, e.title, e.event_at, e.all_day, COALESCE(s.language, 'en')
		FROM calendar_events e
		LEFT JOIN user_settings s ON s.chat_id=e.chat_id
		LEFT JOIN calendar_event_reminder_log l ON l.event_id = e.id
		WHERE e.is_completed = FALSE AND e.reminder_at IS NOT NULL
		  AND e.reminder_at <= $1
		  AND (event_at > $1 OR l.status = 'pending')
		  AND (l.event_id IS NULL OR (l.status = 'pending' AND l.next_attempt_at <= $1 AND (l.locked_until IS NULL OR l.locked_until < $1)))`, now)
	if err != nil {
		log.Printf("event reminder query: %v", err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id, chatID int64
		var title string
		var eventAt time.Time
		var lang botLanguage
		var allDay bool
		if err := rows.Scan(&id, &chatID, &title, &eventAt, &allDay, &lang); err != nil {
			log.Printf("scan event reminder: %v", err)
			continue
		}
		claimed, err := b.claimEventReminder(ctx, id, now)
		if err != nil {
			log.Printf("claim event reminder: %v", err)
			continue
		}
		if !claimed {
			continue
		}
		layout := lang.pick("02.01.2006 в 15:04", "Jan 2, 2006 at 15:04")
		if allDay {
			layout = lang.pick("02.01.2006 · весь день", "Jan 2, 2006 · all day")
		}
		message := fmt.Sprintf(lang.pick("📅 Напоминание о событии\n%s\n%s", "📅 Event reminder\n%s\n%s"), title, eventAt.In(b.config.Timezone).Format(layout))
		if err := b.sendMessage(ctx, chatID, message); err != nil {
			log.Printf("send event reminder: %v", err)
			b.retryEventReminder(ctx, id, err)
			continue
		}
		if _, err := b.db.ExecContext(ctx, `UPDATE calendar_event_reminder_log SET status='sent', sent_at=now(), locked_until=NULL, last_error=NULL WHERE event_id=$1`, id); err != nil {
			log.Printf("mark event reminder sent: %v", err)
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("iterate event reminders: %v", err)
	}
}

func (b *Bot) sendDueReminders(ctx context.Context, hour, minute int) {
	b.sendPendingHomeworkRetries(ctx)
	rows, err := b.db.QueryContext(ctx, `
		SELECT h.id, h.chat_id, h.subject, h.title, h.deadline,
			array_to_json(COALESCE(h.reminder_days, ARRAY[7]::smallint[]))::text, COALESCE(s.language, 'en')
		FROM homework h
		LEFT JOIN user_settings s ON s.chat_id = h.chat_id
		LEFT JOIN homework_status hs ON hs.homework_id = h.id
		LEFT JOIN reminder_log rl ON rl.homework_id = h.id AND rl.reminder_date = (now() AT TIME ZONE $3)::date AND rl.reminder_time = make_time($1, $2, 0)
		WHERE EXISTS (
			SELECT 1 FROM unnest(COALESCE(s.reminder_times, ARRAY['09:00'::TIME])) AS configured(time_value)
			WHERE configured.time_value = make_time($1, $2, 0)
		  )
		  AND COALESCE(hs.is_completed, FALSE) = FALSE
		  AND h.deadline < now() + interval '21 days'
		  AND (rl.homework_id IS NULL OR (rl.status = 'pending' AND rl.next_attempt_at <= now() AND (rl.locked_until IS NULL OR rl.locked_until < now())))
		ORDER BY h.deadline`, hour, minute, b.config.Timezone.String())
	if err != nil {
		log.Printf("reminder query: %v", err)
		return
	}
	defer rows.Close()
	today := time.Now().In(b.config.Timezone).Format("2006-01-02")
	reminderTime := fmt.Sprintf("%02d:%02d", hour, minute)
	for rows.Next() {
		var item homework
		var chatID int64
		var lang botLanguage
		var reminderDaysJSON string
		if err := rows.Scan(&item.ID, &chatID, &item.Subject, &item.Title, &item.Deadline, &reminderDaysJSON, &lang); err != nil {
			log.Print(err)
			continue
		}
		days := domain.CalendarDays(time.Now().In(b.config.Timezone), item.Deadline.In(b.config.Timezone), b.config.Timezone)
		if days > 0 {
			var configuredDays []int
			if err := json.Unmarshal([]byte(reminderDaysJSON), &configuredDays); err != nil {
				log.Printf("decode reminder days: %v", err)
				continue
			}
			selected := false
			for _, configuredDay := range configuredDays {
				if days == configuredDay {
					selected = true
					break
				}
			}
			if !selected {
				continue
			}
		}
		claimed, err := b.claimHomeworkReminder(ctx, item.ID, today, reminderTime)
		if err != nil {
			log.Printf("claim homework reminder: %v", err)
			continue
		}
		if !claimed {
			continue
		}
		message := homeworkReminderMessage(item, time.Now().In(b.config.Timezone), b.config.Timezone, lang)
		if err := b.sendMessage(ctx, chatID, message); err != nil {
			log.Printf("send reminder: %v", err)
			b.retryHomeworkReminder(ctx, item.ID, today, reminderTime, err)
			continue
		}
		if _, err := b.db.ExecContext(ctx, `UPDATE reminder_log SET status='sent', sent_at=now(), locked_until=NULL, last_error=NULL WHERE homework_id=$1 AND reminder_date=$2 AND reminder_time=$3::time`, item.ID, today, reminderTime); err != nil {
			log.Printf("mark homework reminder sent: %v", err)
		}
	}
}

func (b *Bot) sendPendingHomeworkRetries(ctx context.Context) {
	rows, err := b.db.QueryContext(ctx, `
		SELECT rl.homework_id, rl.reminder_date, to_char(rl.reminder_time, 'HH24:MI'), h.chat_id, h.subject, h.title, h.deadline, COALESCE(s.language, 'en')
		FROM reminder_log rl
		JOIN homework h ON h.id=rl.homework_id
		LEFT JOIN user_settings s ON s.chat_id=h.chat_id
		LEFT JOIN homework_status hs ON hs.homework_id=h.id
		WHERE rl.status='pending' AND rl.next_attempt_at<=now() AND (rl.locked_until IS NULL OR rl.locked_until<now())
		  AND COALESCE(hs.is_completed,FALSE)=FALSE
		ORDER BY rl.next_attempt_at LIMIT 100`)
	if err != nil {
		log.Printf("pending homework reminder query: %v", err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id, chatID int64
		var date time.Time
		var lang botLanguage
		var reminderTime string
		var item homework
		if err := rows.Scan(&id, &date, &reminderTime, &chatID, &item.Subject, &item.Title, &item.Deadline, &lang); err != nil {
			log.Printf("scan pending homework reminder: %v", err)
			continue
		}
		dateValue := date.Format("2006-01-02")
		claimed, err := b.claimHomeworkReminder(ctx, id, dateValue, reminderTime)
		if err != nil || !claimed {
			if err != nil {
				log.Printf("claim pending homework reminder: %v", err)
			}
			continue
		}
		message := homeworkReminderMessage(item, time.Now().In(b.config.Timezone), b.config.Timezone, lang)
		if err := b.sendMessage(ctx, chatID, message); err != nil {
			log.Printf("retry homework reminder: %v", err)
			b.retryHomeworkReminder(ctx, id, dateValue, reminderTime, err)
			continue
		}
		if _, err := b.db.ExecContext(ctx, `UPDATE reminder_log SET status='sent', sent_at=now(), locked_until=NULL, last_error=NULL WHERE homework_id=$1 AND reminder_date=$2 AND reminder_time=$3::time`, id, dateValue, reminderTime); err != nil {
			log.Printf("mark retried homework reminder sent: %v", err)
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("iterate pending homework reminders: %v", err)
	}
}

func homeworkReminderMessage(item homework, now time.Time, timezone *time.Location, lang botLanguage) string {
	days := domain.CalendarDays(now, item.Deadline.In(timezone), timezone)
	if lang == "en" {
		status := "Due today"
		if days > 0 {
			status = fmt.Sprintf("Days remaining: %d", days)
		}
		if days < 0 {
			status = fmt.Sprintf("Days overdue: %d", -days)
		}
		return fmt.Sprintf("⏰ %s\n%s — %s\nDeadline: %s", status, item.Subject, item.Title, item.Deadline.In(timezone).Format("Jan 2, 2006"))
	}
	word := "дней"
	if days == 1 {
		word = "день"
	} else if days >= 2 && days <= 4 {
		word = "дня"
	}
	message := fmt.Sprintf("⏰ Напоминание\n%s — %s\nДо дедлайна осталось %d %s (%s).", item.Subject, item.Title, days, word, item.Deadline.In(timezone).Format("02.01.2006"))
	if days < 0 {
		overdueDays := -days
		overdueWord := "дней"
		if overdueDays == 1 {
			overdueWord = "день"
		} else if overdueDays >= 2 && overdueDays <= 4 {
			overdueWord = "дня"
		}
		message = fmt.Sprintf("⚠️ Дедлайн истек %d %s назад\n%s — %s (дедлайн: %s).", overdueDays, overdueWord, item.Subject, item.Title, item.Deadline.In(timezone).Format("02.01.2006"))
	} else if days == 0 {
		message = fmt.Sprintf("⏰ Дедлайн сегодня!\n%s — %s", item.Subject, item.Title)
	}
	return message
}

func (b *Bot) claimHomeworkReminder(ctx context.Context, id int64, date, timeValue string) (bool, error) {
	_, err := b.db.ExecContext(ctx, `INSERT INTO reminder_log (homework_id, reminder_date, reminder_time, status) VALUES ($1,$2,$3::time,'pending') ON CONFLICT DO NOTHING`, id, date, timeValue)
	if err != nil {
		return false, err
	}
	result, err := b.db.ExecContext(ctx, `UPDATE reminder_log SET attempts=attempts+1, locked_until=now()+interval '2 minutes' WHERE homework_id=$1 AND reminder_date=$2 AND reminder_time=$3::time AND status='pending' AND next_attempt_at<=now() AND (locked_until IS NULL OR locked_until<now())`, id, date, timeValue)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

func (b *Bot) claimEventReminder(ctx context.Context, id int64, now time.Time) (bool, error) {
	_, err := b.db.ExecContext(ctx, `INSERT INTO calendar_event_reminder_log (event_id, status) VALUES ($1,'pending') ON CONFLICT DO NOTHING`, id)
	if err != nil {
		return false, err
	}
	result, err := b.db.ExecContext(ctx, `UPDATE calendar_event_reminder_log SET attempts=attempts+1, locked_until=$2+interval '2 minutes' WHERE event_id=$1 AND status='pending' AND next_attempt_at<=$2 AND (locked_until IS NULL OR locked_until<$2)`, id, now)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

func (b *Bot) retryHomeworkReminder(ctx context.Context, id int64, date, timeValue string, sendErr error) {
	_, err := b.db.ExecContext(ctx, `UPDATE reminder_log SET next_attempt_at=now()+(LEAST(3600, (60 * power(2, LEAST(attempts-1, 6)))::integer) * interval '1 second'), locked_until=NULL, last_error=LEFT($4,1000) WHERE homework_id=$1 AND reminder_date=$2 AND reminder_time=$3::time AND status='pending'`, id, date, timeValue, sendErr.Error())
	if err != nil {
		log.Printf("schedule homework reminder retry: %v", err)
	}
}

func (b *Bot) retryEventReminder(ctx context.Context, id int64, sendErr error) {
	_, err := b.db.ExecContext(ctx, `UPDATE calendar_event_reminder_log SET next_attempt_at=now()+(LEAST(3600, (60 * power(2, LEAST(attempts-1, 6)))::integer) * interval '1 second'), locked_until=NULL, last_error=LEFT($2,1000) WHERE event_id=$1 AND status='pending'`, id, sendErr.Error())
	if err != nil {
		log.Printf("schedule event reminder retry: %v", err)
	}
}

func (b *Bot) sendMessage(ctx context.Context, chatID int64, text string) error {
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", b.config.TelegramBotToken)
	form := url.Values{"chat_id": {fmt.Sprint(chatID)}, "text": {text}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := b.client.Do(req)
	if err != nil {
		return errors.New("Telegram delivery failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("telegram status: %s", resp.Status)
	}
	return nil
}

func parseHomework(text string, tz *time.Location, now time.Time) (subject, title string, deadline time.Time, err error) {
	fields := make(map[string]string)
	for _, line := range strings.Split(text, "\n") {
		key, value, found := strings.Cut(line, ":")
		if found {
			key = strings.ToLower(strings.TrimSpace(key))
			switch key {
			case "subject":
				key = "предмет"
			case "task":
				key = "задание"
			case "deadline":
				key = "дедлайн"
			}
			fields[key] = strings.TrimSpace(value)
		}
	}
	subject, title = fields["предмет"], fields["задание"]
	dateText := fields["дедлайн"]
	if subject == "" || title == "" || dateText == "" {
		return "", "", time.Time{}, errors.New("нужны поля «Предмет», «Задание» и «Дедлайн»")
	}
	deadline, err = parseRussianDate(dateText, tz, now)
	if err != nil {
		return "", "", time.Time{}, err
	}
	return subject, title, deadline, nil
}

func parseRussianDate(value string, tz *time.Location, now time.Time) (time.Time, error) {
	value = strings.ToLower(strings.TrimSpace(strings.TrimSuffix(value, ".")))
	for _, layout := range []string{"02.01.2006", "02.01.06", "2006-01-02"} {
		if date, err := time.ParseInLocation(layout, value, tz); err == nil {
			return date, nil
		}
	}
	months := map[string]time.Month{"января": 1, "февраля": 2, "марта": 3, "апреля": 4, "мая": 5, "июня": 6, "июля": 7, "августа": 8, "сентября": 9, "октября": 10, "ноября": 11, "декабря": 12}
	parts := strings.Fields(value)
	if len(parts) < 2 || len(parts) > 3 {
		return time.Time{}, errors.New("используйте дату вида «6 октября» или «06.10.2026»")
	}
	var day, year int
	if _, err := fmt.Sscan(parts[0], &day); err != nil {
		return time.Time{}, errors.New("неверный день дедлайна")
	}
	month, ok := months[parts[1]]
	if !ok {
		return time.Time{}, errors.New("неверный месяц дедлайна")
	}
	year = now.Year()
	if len(parts) == 3 {
		if _, err := fmt.Sscan(parts[2], &year); err != nil {
			return time.Time{}, errors.New("неверный год дедлайна")
		}
	}
	date := time.Date(year, month, day, 0, 0, 0, 0, tz)
	if date.Month() != month || date.Day() != day {
		return time.Time{}, errors.New("такой даты не существует")
	}
	if len(parts) == 2 && date.Before(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, tz)) {
		date = date.AddDate(1, 0, 0)
	}
	return date, nil
}

const formatExample = "Формат:\nПредмет: Разработка безопасного ПО\nЗадание: Практическая 1\nДедлайн: 6 октября"

const editExample = "Формат:\n/edit 3\nПредмет: Разработка безопасного ПО\nЗадание: Практическая 1\nДедлайн: 6 октября"

const helpText = "Присылайте задания в таком виде:\n\n" + formatExample + "\n\nКоманды:\n/list — задания по важности\n/edit НОМЕР — изменить задание (формат ниже)\n/delete НОМЕР — удалить выполненное задание\n/remindtime ЧЧ:ММ — во сколько напоминать каждый день (по умолчанию 09:00)\n\n" + editExample

type botLanguage string

func (b *Bot) chatLanguage(ctx context.Context, chatID int64, fallback string) botLanguage {
	var language string
	if err := b.db.QueryRowContext(ctx, `SELECT language FROM user_settings WHERE chat_id=$1`, chatID).Scan(&language); err == nil && validLanguage(language) {
		return botLanguage(language)
	}
	return botLanguage(normalizedLanguage(fallback))
}

func (l botLanguage) pick(russian, english string) string {
	if l == "en" {
		return english
	}
	return russian
}

const englishExample = "Subject: Software development\nTask: Assignment 1\nDeadline: 2027-10-06"
const englishEditExample = "/edit 3\n" + englishExample
const englishHelp = "Send a task like this:\n\n" + englishExample + "\n\nCommands:\n/list — list tasks by deadline\n/edit NUMBER — edit a task\n/delete NUMBER — delete a task\n/remindtime HH:MM — set the daily reminder time (default 09:00)\n\n" + englishEditExample
