package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"homework-reminder-bot/internal/handler"
	"homework-reminder-bot/internal/repository/postgres"
	"homework-reminder-bot/internal/service"
	webassets "homework-reminder-bot/internal/web/assets"
)

type telegramUser struct {
	ID           int64  `json:"id"`
	LanguageCode string `json:"language_code"`
}

// startWebServer serves the Mini App static files and its JSON API. It blocks
// until the context is cancelled or the server fails to start.
func (b *Bot) startWebServer(ctx context.Context, addr string) error {
	sub, err := fs.Sub(webassets.Files, "miniapp")
	if err != nil {
		return fmt.Errorf("mount miniapp assets: %w", err)
	}

	mux := http.NewServeMux()
	assets := http.FileServer(http.FS(sub))
	website, err := fs.Sub(webassets.Files, "website")
	if err != nil {
		return fmt.Errorf("mount website assets: %w", err)
	}
	websiteFiles := http.FileServer(http.FS(website))
	mux.Handle("/favicon.png", websiteFiles)
	mux.Handle("/site.css", websiteFiles)
	mux.Handle("/site.js", websiteFiles)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFileFS(w, r, website, "index.html")
			return
		}
		assets.ServeHTTP(w, r)
	})
	mux.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) { http.ServeFileFS(w, r, sub, "index.html") })
	userService := service.NewUserService(postgres.NewUserRepository(b.db))
	authService := service.NewAuthService(postgres.NewAuthRepository(b.db), b.config.JWTSecret)
	authHandler := newAuthHandler(authService, b.limiter, b.config.TrustProxyHeaders)
	mux.HandleFunc("/api/auth/register", authHandler.register)
	mux.HandleFunc("/api/auth/login", authHandler.login)
	mux.HandleFunc("/api/auth/refresh", authHandler.refresh)
	mux.HandleFunc("/api/auth/logout", authHandler.logout)
	mux.HandleFunc("/api/auth/link-code", authHandler.linkCode)
	homeworkRepository := postgres.NewHomeworkRepository(b.db)
	homeworkService := service.NewHomeworkService(homeworkRepository, b.config.Timezone)
	homeworkHandler := handler.NewHomeworkHandler(homeworkService, b.config.Timezone)
	mux.HandleFunc("/api/homework", b.withAuth(homeworkHandler.Collection, userService, authService))
	mux.HandleFunc("/api/homework/", b.withAuth(homeworkHandler.Item, userService, authService))
	mux.HandleFunc("/api/events", b.withAuth(b.handleEvents, userService, authService))
	mux.HandleFunc("/api/events/", b.withAuth(b.handleEventItem, userService, authService))
	mux.HandleFunc("/api/event-schedules", b.withAuth(b.handleEventSchedules, userService, authService))
	mux.HandleFunc("/api/event-schedules/", b.withAuth(b.handleStopEventSchedule, userService, authService))
	mux.HandleFunc("/api/calendar-order", b.withAuth(b.handleCalendarOrder, userService, authService))
	mux.HandleFunc("/api/settings", b.withAuth(b.handleSettings, userService, authService))
	mux.HandleFunc("/api/analytics", b.withAuth(b.handleAnalytics, userService, authService))
	mux.HandleFunc("/api/analytics/day", b.withAuth(b.handleAnalyticsDay, userService, authService))
	mux.HandleFunc("/api/analytics/items", b.withAuth(b.handleAnalyticsItems, userService, authService))

	server := &http.Server{
		Addr:              addr,
		Handler:           logRequests(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       20 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful web server shutdown: %v; closing active connections", err)
			if closeErr := server.Close(); closeErr != nil {
				log.Printf("force web server close: %v", closeErr)
			}
		}
	}()

	log.Printf("mini app server listening on %s", addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		}
		next.ServeHTTP(w, r)
		log.Printf("%s %s", r.Method, r.URL.Path)
	})
}

// withAuth validates the Telegram Mini App initData sent by the frontend in the
// X-Telegram-Init-Data header and passes the authenticated Telegram user id
// through to the wrapped handler. The user id doubles as the chat_id used
// everywhere else in this app, since the bot only ever talks to users 1:1.
func (b *Bot) withAuth(next func(w http.ResponseWriter, r *http.Request, userID int64), users *service.UserService, auth *service.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if header := r.Header.Get("Authorization"); strings.HasPrefix(header, "Bearer ") {
			userID, err := auth.ValidateAccess(r.Context(), strings.TrimPrefix(header, "Bearer "))
			if err != nil {
				http.Error(w, "invalid access token", http.StatusUnauthorized)
				return
			}
			next(w, r, userID)
			return
		}
		initData := r.Header.Get("X-Telegram-Init-Data")
		if initData == "" {
			http.Error(w, "missing init data", http.StatusUnauthorized)
			return
		}
		userID, err := validateInitData(initData, b.config.TelegramBotToken)
		if err != nil {
			http.Error(w, "invalid init data: "+err.Error(), http.StatusUnauthorized)
			return
		}
		if err := users.EnsureExists(r.Context(), userID, telegramLanguageFromInitData(initData)); err != nil {
			log.Printf("ensure mini app user %d: %v", userID, err)
			http.Error(w, "could not initialize user", http.StatusInternalServerError)
			return
		}
		next(w, r, userID)
	}
}

// validateInitData checks the Telegram WebApp init-data signature per
// https://core.telegram.org/bots/webapps#validating-data-received-via-the-mini-app
// and returns the authenticated user's Telegram id.
func validateInitData(initData, botToken string) (int64, error) {
	if len(initData) == 0 || len(initData) > 16<<10 {
		return 0, errors.New("invalid init data size")
	}
	values, err := url.ParseQuery(initData)
	if err != nil {
		return 0, fmt.Errorf("parse init data: %w", err)
	}
	for key, value := range values {
		if len(value) != 1 {
			return 0, fmt.Errorf("duplicate init data field %q", key)
		}
	}

	receivedHash := values.Get("hash")
	if receivedHash == "" {
		return 0, errors.New("missing hash")
	}
	values.Del("hash")

	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, k+"="+values.Get(k))
	}
	dataCheckString := strings.Join(pairs, "\n")

	secretKeyMAC := hmac.New(sha256.New, []byte("WebAppData"))
	secretKeyMAC.Write([]byte(botToken))
	secretKey := secretKeyMAC.Sum(nil)

	mac := hmac.New(sha256.New, secretKey)
	mac.Write([]byte(dataCheckString))
	computedHash := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(computedHash), []byte(receivedHash)) {
		return 0, errors.New("hash mismatch")
	}

	authDate, err := strconv.ParseInt(values.Get("auth_date"), 10, 64)
	if err != nil || authDate <= 0 {
		return 0, errors.New("missing or invalid auth date")
	}
	issuedAt := time.Unix(authDate, 0)
	if time.Since(issuedAt) > 24*time.Hour || issuedAt.After(time.Now().Add(time.Minute)) {
		return 0, errors.New("init data expired or issued in the future")
	}

	userJSON := values.Get("user")
	if userJSON == "" {
		return 0, errors.New("missing user field")
	}
	var user telegramUser
	if err := json.Unmarshal([]byte(userJSON), &user); err != nil {
		return 0, fmt.Errorf("parse user field: %w", err)
	}
	if user.ID == 0 {
		return 0, errors.New("missing user id")
	}
	return user.ID, nil
}

type apiAnalytics struct {
	TotalCompletedOnTime int                  `json:"total_completed_on_time"`
	TotalUncompleted     int                  `json:"total_uncompleted"`
	TotalOverdue         int                  `json:"total_overdue"`
	CompletedThisWeek    int                  `json:"completed_this_week"`
	CompletedThisMonth   int                  `json:"completed_this_month"`
	PreviousMonthTotal   int                  `json:"previous_month_total"`
	CompletedOnTime      int                  `json:"completed_on_time"`
	CompletedLate        int                  `json:"completed_late"`
	Uncompleted          int                  `json:"uncompleted"`
	Overdue              int                  `json:"overdue"`
	WeekStart            string               `json:"week_start"`
	WeekEnd              string               `json:"week_end"`
	Month                string               `json:"month"`
	CurrentMonth         string               `json:"current_month"`
	WeekDays             []apiDailyCompletion `json:"week_days"`
	MonthDays            []apiDailyCompletion `json:"month_days"`
}

type apiDailyCompletion struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

func (b *Bot) handleAnalytics(w http.ResponseWriter, r *http.Request, userID int64) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	now := time.Now().In(b.config.Timezone)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, b.config.Timezone)
	monthParam := strings.TrimSpace(r.URL.Query().Get("month"))
	if monthParam != "" {
		parsedMonth, err := time.ParseInLocation("2006-01", monthParam, b.config.Timezone)
		if err != nil || parsedMonth.Format("2006-01") != monthParam {
			http.Error(w, "month must be in YYYY-MM format", http.StatusBadRequest)
			return
		}
		monthStart = time.Date(parsedMonth.Year(), parsedMonth.Month(), 1, 0, 0, 0, 0, b.config.Timezone)
	}
	monthEnd := monthStart.AddDate(0, 1, 0)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, b.config.Timezone)
	weekStart := analyticsWeekStart(today)
	weekEnd := weekStart.AddDate(0, 0, 7)
	var result apiAnalytics
	result.WeekStart = weekStart.Format("2006-01-02")
	result.WeekEnd = weekEnd.AddDate(0, 0, -1).Format("2006-01-02")
	result.Month = monthStart.Format("2006-01")
	result.CurrentMonth = now.Format("2006-01")
	rows, err := b.db.QueryContext(r.Context(), analyticsRecords+`
		SELECT (completed_at AT TIME ZONE $2)::date,
			COUNT(*) FILTER (WHERE completed), COUNT(*) FILTER (WHERE on_time),
			COUNT(*) FILTER (WHERE NOT completed), COUNT(*) FILTER (WHERE overdue)
		FROM records GROUP BY 1`, userID, b.config.Timezone.String(), today)
	if err != nil {
		log.Printf("get analytics: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	counts := make(map[string]int)
	onTimeCounts := make(map[string]int)
	previousStart := monthStart.AddDate(0, -1, 0).Format("2006-01-02")
	currentStart := monthStart.Format("2006-01-02")
	for rows.Next() {
		var date sql.NullTime
		var done, onTime, unfinished, overdue int
		if err := rows.Scan(&date, &done, &onTime, &unfinished, &overdue); err != nil {
			log.Printf("scan analytics: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		result.TotalCompletedOnTime += onTime
		result.Uncompleted += unfinished
		result.Overdue += overdue
		if date.Valid {
			key := date.Time.Format("2006-01-02")
			counts[key] = done
			onTimeCounts[key] = onTime
			if key >= previousStart && key < currentStart {
				result.PreviousMonthTotal += done
			}
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("read analytics: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	var openEvents, overdueEvents int
	if err := b.db.QueryRowContext(r.Context(), `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE event_at < $2)
		FROM calendar_events WHERE chat_id = $1 AND NOT is_completed`, userID, now).Scan(&openEvents, &overdueEvents); err != nil {
		log.Printf("get open event counts: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	result.TotalUncompleted = result.Uncompleted + openEvents
	result.TotalOverdue = result.Overdue + overdueEvents
	result.WeekDays, result.CompletedThisWeek = dailyCompletions(weekStart, weekEnd, counts)
	result.MonthDays, result.CompletedThisMonth, result.CompletedOnTime, result.CompletedLate = analyticsMonthCompletions(monthStart, monthEnd, counts, onTimeCounts)
	writeJSON(w, result)
}

func analyticsWeekStart(today time.Time) time.Time {
	daysSinceMonday := (int(today.Weekday()) + 6) % 7
	return today.AddDate(0, 0, -daysSinceMonday)
}

func dailyCompletions(start, end time.Time, counts map[string]int) ([]apiDailyCompletion, int) {
	var days []apiDailyCompletion
	total := 0
	for day := start; day.Before(end); day = day.AddDate(0, 0, 1) {
		key := day.Format("2006-01-02")
		days = append(days, apiDailyCompletion{Date: key, Count: counts[key]})
		total += counts[key]
	}
	return days, total
}

// analyticsMonthCompletions partitions the selected month's completions by
// whether their original deadline was met.
func analyticsMonthCompletions(start, end time.Time, counts, onTimeCounts map[string]int) ([]apiDailyCompletion, int, int, int) {
	days, total := dailyCompletions(start, end, counts)
	onTime := 0
	for _, day := range days {
		onTime += onTimeCounts[day.Date]
	}
	return days, total, onTime, total - onTime
}

// Open tasks follow the To Do tabs. Calendar events contribute only when
// completed, using their exact due time instead of the end of the day.
const analyticsRecords = `
	WITH records AS (
		SELECT h.id, 'task' AS kind, h.subject, h.title, h.deadline,
			COALESCE(s.is_completed, FALSE) AS completed,
			CASE WHEN s.is_completed THEN s.completed_at END AS completed_at,
			s.is_completed AND (s.completed_at AT TIME ZONE $2)::date <=
				(COALESCE(s.completed_deadline, h.deadline) AT TIME ZONE $2)::date AS on_time,
			NOT COALESCE(s.is_completed, FALSE) AND h.deadline < $3 AS overdue
		FROM homework h LEFT JOIN homework_status s ON s.homework_id=h.id
		WHERE h.chat_id=$1
		UNION ALL
		SELECT id, 'event', '', title, event_at, TRUE, completed_at,
			completed_at <= COALESCE(completed_deadline, event_at), FALSE
		FROM calendar_events WHERE chat_id=$1 AND is_completed
	)`

type apiCompletedItem struct {
	ID          int64  `json:"id"`
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Subject     string `json:"subject,omitempty"`
	Deadline    string `json:"deadline,omitempty"`
	CompletedAt string `json:"completed_at,omitempty"`
}

func (b *Bot) handleAnalyticsDay(w http.ResponseWriter, r *http.Request, userID int64) {
	b.analyticsItems(w, r, userID, "day")
}

func (b *Bot) handleAnalyticsItems(w http.ResponseWriter, r *http.Request, userID int64) {
	b.analyticsItems(w, r, userID, r.URL.Query().Get("metric"))
}

func (b *Bot) analyticsItems(w http.ResponseWriter, r *http.Request, userID int64, metric string) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	loc := b.config.Timezone
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	args := []any{userID, loc.String(), today}
	var filter string
	switch metric {
	case "week", "month", "day", "on_time", "late":
		start := analyticsWeekStart(today)
		end := start.AddDate(0, 0, 7)
		if metric != "week" {
			layout, value := "2006-01", r.URL.Query().Get("month")
			if metric == "day" {
				layout, value = "2006-01-02", r.URL.Query().Get("date")
			}
			if value == "" && (metric == "on_time" || metric == "late") {
				value = now.Format("2006-01")
			}
			var err error
			start, err = time.ParseInLocation(layout, value, loc)
			if err != nil || start.Format(layout) != value {
				http.Error(w, "invalid analytics period", http.StatusBadRequest)
				return
			}
			end = start.AddDate(0, 1, 0)
			if metric == "day" {
				end = start.AddDate(0, 0, 1)
			}
		}
		filter = "completed_at >= $4 AND completed_at < $5"
		args = append(args, start, end)
		if metric == "on_time" {
			filter += " AND completed AND on_time"
		} else if metric == "late" {
			filter += " AND completed AND on_time IS NOT TRUE"
		}
	case "uncompleted":
		filter = "NOT completed"
	case "overdue":
		filter = "overdue"
	default:
		http.Error(w, "invalid metric", http.StatusBadRequest)
		return
	}
	rows, err := b.db.QueryContext(r.Context(), analyticsRecords+`
		SELECT id, kind, subject, title, deadline, completed_at FROM records
		WHERE `+filter+` ORDER BY completed_at DESC NULLS LAST, deadline, id`, args...)
	if err != nil {
		log.Printf("get analytics items: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	items := make([]apiCompletedItem, 0)
	for rows.Next() {
		var item apiCompletedItem
		var deadline time.Time
		var completed sql.NullTime
		if err := rows.Scan(&item.ID, &item.Kind, &item.Subject, &item.Title, &deadline, &completed); err != nil {
			log.Printf("scan analytics item: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		item.Deadline = deadline.In(loc).Format("2006-01-02")
		if completed.Valid {
			item.CompletedAt = completed.Time.In(loc).Format(time.RFC3339)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		log.Printf("read analytics items: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, items)
}

// apiSettings is the JSON shape for the mini app's reminder-time setting.
type apiSettings struct {
	AccountID     string   `json:"account_id,omitempty"`
	ReminderTimes []string `json:"reminder_times"` // HH:MM, 24h
	Language      string   `json:"language"`
	DesignTheme   string   `json:"design_theme"`
	LiquidAccent  string   `json:"liquid_accent"`
	ColorScheme   string   `json:"color_scheme"`
}

func validLiquidAccent(value string) bool {
	switch value {
	case "blue", "purple", "pink", "red", "orange", "green", "teal", "graphite":
		return true
	default:
		return false
	}
}

func (b *Bot) handleSettings(w http.ResponseWriter, r *http.Request, userID int64) {
	switch r.Method {
	case http.MethodGet:
		b.apiGetSettings(w, r, userID)
	case http.MethodPut:
		b.apiPutSettings(w, r, userID)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (b *Bot) apiGetSettings(w http.ResponseWriter, r *http.Request, userID int64) {
	var timesJSON string
	var language string
	var theme string
	var accent string
	var colorScheme string
	err := b.db.QueryRowContext(r.Context(),
		`SELECT array_to_json(reminder_times)::text, language, design_theme, liquid_accent, color_scheme FROM user_settings WHERE chat_id = $1`, userID,
	).Scan(&timesJSON, &language, &theme, &accent, &colorScheme)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Printf("get settings: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		timesJSON, language, theme = `["09:00:00"]`, telegramLanguageFromInitData(r.Header.Get("X-Telegram-Init-Data")), "liquid"
		accent = "blue"
		colorScheme = "system"
	}
	var dbTimes []string
	if err := json.Unmarshal([]byte(timesJSON), &dbTimes); err != nil {
		log.Printf("decode reminder times: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	for i, value := range dbTimes {
		parsed, err := time.Parse("15:04:05", value)
		if err != nil {
			parsed, err = time.Parse("15:04", value)
		}
		if err != nil {
			log.Printf("decode reminder time %q: %v", value, err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		dbTimes[i] = parsed.Format("15:04")
	}
	writeJSON(w, apiSettings{AccountID: strconv.FormatInt(userID, 10), ReminderTimes: dbTimes, Language: language, DesignTheme: theme, LiquidAccent: accent, ColorScheme: colorScheme})
}

func (b *Bot) apiPutSettings(w http.ResponseWriter, r *http.Request, userID int64) {
	var req apiSettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	updateReminderTimes := req.ReminderTimes != nil
	if updateReminderTimes && (len(req.ReminderTimes) == 0 || len(req.ReminderTimes) > 8) {
		http.Error(w, "choose between 1 and 8 reminder times", http.StatusBadRequest)
		return
	}
	times := make([]string, 0, len(req.ReminderTimes))
	seenTimes := make(map[string]bool, len(req.ReminderTimes))
	for _, value := range req.ReminderTimes {
		parsed, err := time.Parse("15:04", strings.TrimSpace(value))
		if err != nil {
			http.Error(w, "reminder_times must use HH:MM format", http.StatusBadRequest)
			return
		}
		value = parsed.Format("15:04")
		if seenTimes[value] {
			http.Error(w, "reminder times must be unique", http.StatusBadRequest)
			return
		}
		seenTimes[value] = true
		times = append(times, value)
	}
	if !updateReminderTimes {
		// Defaults apply only to new users; appearance updates preserve existing reminders.
		times = []string{"09:00"}
	}
	req.Language = strings.TrimSpace(req.Language)
	if req.Language != "" && !validLanguage(req.Language) {
		http.Error(w, "unsupported language", http.StatusBadRequest)
		return
	}
	req.DesignTheme = strings.TrimSpace(req.DesignTheme)
	if req.DesignTheme != "" && req.DesignTheme != "classic" && req.DesignTheme != "liquid" {
		http.Error(w, "design_theme must be classic or liquid", http.StatusBadRequest)
		return
	}
	req.LiquidAccent = strings.TrimSpace(req.LiquidAccent)
	if req.LiquidAccent != "" && !validLiquidAccent(req.LiquidAccent) {
		http.Error(w, "unsupported liquid_accent", http.StatusBadRequest)
		return
	}
	language := req.Language
	req.ColorScheme = strings.TrimSpace(req.ColorScheme)
	if req.ColorScheme != "" && req.ColorScheme != "system" && req.ColorScheme != "light" && req.ColorScheme != "dark" {
		http.Error(w, "color_scheme must be system, light or dark", http.StatusBadRequest)
		return
	}
	colorScheme := req.ColorScheme
	theme := req.DesignTheme
	accent := req.LiquidAccent
	if language == "" || theme == "" || accent == "" || colorScheme == "" {
		var currentLanguage, currentTheme, currentAccent, currentColorScheme string
		err := b.db.QueryRowContext(r.Context(), `SELECT language, design_theme, liquid_accent, color_scheme FROM user_settings WHERE chat_id = $1`, userID).Scan(&currentLanguage, &currentTheme, &currentAccent, &currentColorScheme)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			log.Printf("get settings before update: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		if errors.Is(err, sql.ErrNoRows) {
			currentLanguage, currentTheme = telegramLanguageFromInitData(r.Header.Get("X-Telegram-Init-Data")), "liquid"
			currentAccent = "blue"
			currentColorScheme = "system"
		}
		if language == "" {
			language = currentLanguage
		}
		if theme == "" {
			theme = currentTheme
		}
		if accent == "" {
			accent = currentAccent
		}
		if colorScheme == "" {
			colorScheme = currentColorScheme
		}
	}
	_, err := b.db.ExecContext(r.Context(), `
		INSERT INTO user_settings (chat_id, reminder_hour, reminder_minute, reminder_times, language, design_theme, liquid_accent, color_scheme, updated_at)
		VALUES ($1, $2, $3, string_to_array($4, ',')::time[], $5, $6, $7, $8, now())
		ON CONFLICT (chat_id) DO UPDATE SET
			reminder_hour = CASE WHEN $9 THEN $2 ELSE user_settings.reminder_hour END,
			reminder_minute = CASE WHEN $9 THEN $3 ELSE user_settings.reminder_minute END,
			reminder_times = CASE WHEN $9 THEN string_to_array($4, ',')::time[] ELSE user_settings.reminder_times END,
			language = $5, design_theme = $6, liquid_accent = $7, color_scheme = $8, updated_at = now()`,
		userID, mustParseClock(times[0]), mustParseClockMinute(times[0]), strings.Join(times, ","), language, theme, accent, colorScheme, updateReminderTimes)
	if err != nil {
		log.Printf("put settings: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	b.apiGetSettings(w, r, userID)
}

// telegramLanguageFromInitData reads the locale from Telegram's authenticated
// Web App user object. English is the fallback for missing or unsupported locales.
func telegramLanguageFromInitData(initData string) string {
	values, err := url.ParseQuery(initData)
	if err != nil {
		return "en"
	}
	var user telegramUser
	if err := json.Unmarshal([]byte(values.Get("user")), &user); err != nil {
		return "en"
	}
	language := strings.ToLower(strings.TrimSpace(user.LanguageCode))
	if i := strings.IndexAny(language, "-_"); i >= 0 {
		language = language[:i]
	}
	if validLanguage(language) {
		return language
	}
	return "en"
}

func validLanguage(language string) bool {
	switch language {
	case "ru", "en", "zh", "es", "ar", "hy":
		return true
	default:
		return false
	}
}

func mustParseClock(value string) int {
	parsed, _ := time.Parse("15:04", value)
	return parsed.Hour()
}

func mustParseClockMinute(value string) int {
	parsed, _ := time.Parse("15:04", value)
	return parsed.Minute()
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

// setMenuButton configures the bot's persistent menu button to open the Mini
// App. It's a no-op if MiniAppURL isn't configured.
func (b *Bot) setMenuButton(ctx context.Context) error {
	if b.config.MiniAppURL == "" {
		return nil
	}
	type webAppInfo struct {
		URL string `json:"url"`
	}
	type menuButton struct {
		Type   string      `json:"type"`
		Text   string      `json:"text"`
		WebApp *webAppInfo `json:"web_app"`
	}
	payload := struct {
		MenuButton menuButton `json:"menu_button"`
	}{
		MenuButton: menuButton{Type: "web_app", Text: "ToDoUniversity", WebApp: &webAppInfo{URL: b.config.MiniAppURL}},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/setChatMenuButton", b.config.TelegramBotToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(body)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("telegram status: %s", resp.Status)
	}
	return nil
}

// sendWebAppButton sends a text message with an inline button that opens the
// Mini App directly inside Telegram.
func (b *Bot) sendWebAppButton(ctx context.Context, chatID int64, text, buttonText, appURL string) error {
	type webAppInfo struct {
		URL string `json:"url"`
	}
	type inlineButton struct {
		Text   string      `json:"text"`
		WebApp *webAppInfo `json:"web_app"`
	}
	keyboard := struct {
		InlineKeyboard [][]inlineButton `json:"inline_keyboard"`
	}{
		InlineKeyboard: [][]inlineButton{{{Text: buttonText, WebApp: &webAppInfo{URL: appURL}}}},
	}
	markup, err := json.Marshal(keyboard)
	if err != nil {
		return err
	}
	return b.sendKeyboard(ctx, chatID, text, string(markup))
}
func (b *Bot) sendKeyboard(ctx context.Context, chatID int64, text, markup string) error {
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", b.config.TelegramBotToken)
	form := url.Values{"chat_id": {fmt.Sprint(chatID)}, "text": {text}, "reply_markup": {string(markup)}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := b.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("telegram status: %s", resp.Status)
	}
	return nil
}

func (b *Bot) handleCalendarOrder(w http.ResponseWriter, r *http.Request, userID int64) {
	switch r.Method {
	case http.MethodGet:
		var orders string
		err := b.db.QueryRowContext(r.Context(), `SELECT COALESCE(jsonb_object_agg(to_char(day,'YYYY-MM-DD'),keys),'{}') FROM calendar_day_order WHERE chat_id=$1`, userID).Scan(&orders)
		if err != nil {
			http.Error(w, "load order failed", 500)
			return
		}
		writeJSON(w, json.RawMessage(orders))
	case http.MethodPut:
		var req struct {
			Day  string
			Keys []string
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil || req.Keys == nil {
			http.Error(w, "invalid order", 400)
			return
		}
		if _, err := time.Parse("2006-01-02", req.Day); err != nil {
			http.Error(w, "invalid day", 400)
			return
		}
		keys, _ := json.Marshal(req.Keys)
		_, err := b.db.ExecContext(r.Context(), `INSERT INTO calendar_day_order(chat_id,day,keys) VALUES($1,$2,$3) ON CONFLICT(chat_id,day) DO UPDATE SET keys=excluded.keys`, userID, req.Day, string(keys))
		if err != nil {
			http.Error(w, "save order failed", 500)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
