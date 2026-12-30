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
	mux.HandleFunc("/api/settings", b.withAuth(b.handleSettings, userService, authService))
	mux.HandleFunc("/api/analytics", b.withAuth(b.handleAnalytics, userService, authService))
	mux.HandleFunc("/api/analytics/day", b.withAuth(b.handleAnalyticsDay, userService, authService))
	mux.HandleFunc("/api/analytics/recommendations", b.withAuth(b.handleAnalyticsRecommendations, userService, authService))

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

type analyticsRecommendationsRequest struct {
	Language string `json:"language"`
	Month    string `json:"month"`
}

func (b *Bot) handleAnalyticsRecommendations(w http.ResponseWriter, r *http.Request, userID int64) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if b.config.GeminiAPIKey == "" {
		http.Error(w, "GEMINI_API_KEY is not configured", http.StatusServiceUnavailable)
		return
	}
	var req analyticsRecommendationsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	language := strings.ToLower(strings.TrimSpace(req.Language))
	switch language {
	case "ru", "en", "zh", "es", "ar", "hy":
	default:
		language = "ru"
	}
	stats, err := b.analyticsSnapshot(r.Context(), userID, req.Month)
	if err != nil {
		log.Printf("build analytics recommendations data: %v", err)
		http.Error(w, "could not load analytics", http.StatusInternalServerError)
		return
	}
	answer, err := b.recommendations.Generate(r.Context(), language, stats)
	if err != nil {
		log.Printf("generate analytics recommendations: %v", err)
		http.Error(w, "could not generate recommendations", http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]string{"recommendations": answer})
}

type recommendationSnapshot struct {
	apiAnalytics
	Tasks  []service.RecommendationTaskContext  `json:"tasks"`
	Events []service.RecommendationEventContext `json:"upcoming_events"`
}

func (b *Bot) analyticsSnapshot(ctx context.Context, userID int64, monthParam string) ([]byte, error) {
	var result recommendationSnapshot
	now := time.Now().In(b.config.Timezone)
	daysSinceMonday := (int(now.Weekday()) + 6) % 7
	weekStart := time.Date(now.Year(), now.Month(), now.Day()-daysSinceMonday, 0, 0, 0, 0, b.config.Timezone)
	weekEnd := weekStart.AddDate(0, 0, 7)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, b.config.Timezone)
	if monthParam != "" {
		parsed, err := time.ParseInLocation("2006-01", monthParam, b.config.Timezone)
		if err != nil || parsed.Format("2006-01") != monthParam {
			return nil, fmt.Errorf("invalid analytics month")
		}
		monthStart = time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, b.config.Timezone)
	}
	monthEnd := monthStart.AddDate(0, 1, 0)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, b.config.Timezone)
	result.WeekDays = make([]apiDailyCompletion, 0, 7)
	result.MonthDays = make([]apiDailyCompletion, 0, monthEnd.Day())
	if err := b.db.QueryRowContext(ctx, `SELECT COUNT(*) FILTER (WHERE completed=FALSE), COUNT(*) FILTER (WHERE completed=FALSE AND due_at<$2) FROM (
		SELECT COALESCE(s.is_completed,FALSE) AS completed,h.deadline AS due_at FROM homework h LEFT JOIN homework_status s ON s.homework_id=h.id WHERE h.chat_id=$1
		UNION ALL SELECT is_completed,event_at FROM calendar_events WHERE chat_id=$1) tasks`, userID, today).Scan(&result.Uncompleted, &result.Overdue); err != nil {
		return nil, err
	}
	if err := b.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM homework h JOIN homework_status s ON s.homework_id=h.id WHERE h.chat_id=$1 AND s.is_completed=TRUE AND s.completed_at IS NOT NULL AND (s.completed_at AT TIME ZONE $2)::date <= (h.deadline AT TIME ZONE $2)::date`, userID, b.config.Timezone.String()).Scan(&result.CompletedOnTime); err != nil {
		return nil, err
	}
	week, err := b.completionCounts(ctx, userID, weekStart, weekEnd)
	if err != nil {
		return nil, err
	}
	month, err := b.completionCounts(ctx, userID, monthStart, monthEnd)
	if err != nil {
		return nil, err
	}
	for date := weekStart; date.Before(weekEnd); date = date.AddDate(0, 0, 1) {
		key := date.Format("2006-01-02")
		count := week[key]
		result.WeekDays = append(result.WeekDays, apiDailyCompletion{Date: key, Count: count})
		result.CompletedThisWeek += count
	}
	for date := monthStart; date.Before(monthEnd); date = date.AddDate(0, 0, 1) {
		key := date.Format("2006-01-02")
		count := month[key]
		result.MonthDays = append(result.MonthDays, apiDailyCompletion{Date: key, Count: count})
		result.CompletedThisMonth += count
	}
	// Give Gemini useful personal context without forwarding free-form notes.
	result.Tasks = make([]service.RecommendationTaskContext, 0)
	taskRows, err := b.db.QueryContext(ctx, `SELECT h.subject, h.title, h.priority, h.deadline
		FROM homework h LEFT JOIN homework_status s ON s.homework_id=h.id
		WHERE h.chat_id=$1 AND COALESCE(s.is_completed,FALSE)=FALSE
		ORDER BY h.deadline, CASE h.priority WHEN 'high' THEN 0 WHEN 'medium' THEN 1 ELSE 2 END
		LIMIT 50`, userID)
	if err != nil {
		return nil, err
	}
	for taskRows.Next() {
		var item service.RecommendationTaskContext
		var deadline time.Time
		if err := taskRows.Scan(&item.Subject, &item.Title, &item.Priority, &deadline); err != nil {
			taskRows.Close()
			return nil, err
		}
		item.Deadline = deadline.In(b.config.Timezone).Format("2006-01-02")
		result.Tasks = append(result.Tasks, item)
	}
	if err := taskRows.Err(); err != nil {
		taskRows.Close()
		return nil, err
	}
	taskRows.Close()
	result.Events = make([]service.RecommendationEventContext, 0)
	eventRows, err := b.db.QueryContext(ctx, `SELECT title, event_at FROM calendar_events
		WHERE chat_id=$1 AND is_completed=FALSE AND event_at >= $2 AND event_at < $3
		ORDER BY event_at LIMIT 30`, userID, today, today.AddDate(0, 0, 14))
	if err != nil {
		return nil, err
	}
	for eventRows.Next() {
		var item service.RecommendationEventContext
		var at time.Time
		if err := eventRows.Scan(&item.Title, &at); err != nil {
			eventRows.Close()
			return nil, err
		}
		item.At = at.In(b.config.Timezone).Format("2006-01-02 15:04")
		result.Events = append(result.Events, item)
	}
	if err := eventRows.Err(); err != nil {
		eventRows.Close()
		return nil, err
	}
	eventRows.Close()
	return json.Marshal(result)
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
	DueThisMonth       int                  `json:"due_this_month"`
	CompletedThisWeek  int                  `json:"completed_this_week"`
	CompletedThisMonth int                  `json:"completed_this_month"`
	CompletedOnTime    int                  `json:"completed_on_time"`
	Uncompleted        int                  `json:"uncompleted"`
	Overdue            int                  `json:"overdue"`
	WeekStart          string               `json:"week_start"`
	WeekEnd            string               `json:"week_end"`
	Month              string               `json:"month"`
	CurrentMonth       string               `json:"current_month"`
	WeekDays           []apiDailyCompletion `json:"week_days"`
	MonthDays          []apiDailyCompletion `json:"month_days"`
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
	daysSinceMonday := (int(now.Weekday()) + 6) % 7
	weekStart := time.Date(now.Year(), now.Month(), now.Day()-daysSinceMonday, 0, 0, 0, 0, b.config.Timezone)
	weekEnd := weekStart.AddDate(0, 0, 7)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, b.config.Timezone)
	var result apiAnalytics
	result.WeekStart = weekStart.Format("2006-01-02")
	result.WeekEnd = weekEnd.AddDate(0, 0, -1).Format("2006-01-02")
	result.Month = monthStart.Format("2006-01")
	result.CurrentMonth = now.Format("2006-01")
	err := b.db.QueryRowContext(r.Context(), `
		SELECT
			COUNT(*) FILTER (WHERE completed = FALSE),
			COUNT(*) FILTER (WHERE completed = FALSE AND due_at < $2),
			COUNT(*) FILTER (WHERE due_at >= $3 AND due_at < $4)
		FROM (
			SELECT COALESCE(s.is_completed, FALSE) AS completed, h.deadline AS due_at FROM homework h LEFT JOIN homework_status s ON s.homework_id = h.id WHERE h.chat_id = $1
			UNION ALL
			SELECT is_completed, event_at FROM calendar_events WHERE chat_id = $1
		) all_tasks`, userID, today, monthStart, monthEnd).Scan(
		&result.Uncompleted, &result.Overdue, &result.DueThisMonth)
	if err != nil {
		log.Printf("get analytics: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if err := b.db.QueryRowContext(r.Context(), `
		SELECT COUNT(*)
		FROM homework h
		JOIN homework_status s ON s.homework_id = h.id
		WHERE h.chat_id = $1 AND s.is_completed = TRUE AND s.completed_at IS NOT NULL
		  AND (s.completed_at AT TIME ZONE $2)::date <= (h.deadline AT TIME ZONE $2)::date`,
		userID, b.config.Timezone.String()).Scan(&result.CompletedOnTime); err != nil {
		log.Printf("get on-time completion count: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	weekCounts, err := b.completionCounts(r.Context(), userID, weekStart, weekEnd)
	if err != nil {
		log.Printf("get weekly completion counts: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	monthCounts, err := b.completionCounts(r.Context(), userID, monthStart, monthEnd)
	if err != nil {
		log.Printf("get monthly completion counts: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	result.WeekDays = make([]apiDailyCompletion, 0, 7)
	for date := weekStart; date.Before(weekEnd); date = date.AddDate(0, 0, 1) {
		key := date.Format("2006-01-02")
		count := weekCounts[key]
		result.WeekDays = append(result.WeekDays, apiDailyCompletion{Date: key, Count: count})
		result.CompletedThisWeek += count
	}
	monthDays := monthEnd.Day()
	result.MonthDays = make([]apiDailyCompletion, 0, monthDays)
	for date := monthStart; date.Before(monthEnd); date = date.AddDate(0, 0, 1) {
		key := date.Format("2006-01-02")
		count := monthCounts[key]
		result.MonthDays = append(result.MonthDays, apiDailyCompletion{Date: key, Count: count})
		result.CompletedThisMonth += count
	}
	writeJSON(w, result)
}

func (b *Bot) completionCounts(ctx context.Context, userID int64, from, to time.Time) (map[string]int, error) {
	rows, err := b.db.QueryContext(ctx, `
		SELECT TO_CHAR((completed_at AT TIME ZONE $4)::date, 'YYYY-MM-DD'), COUNT(*)
		FROM (
			SELECT s.completed_at FROM homework_status s JOIN homework h ON h.id = s.homework_id WHERE h.chat_id = $1 AND s.is_completed = TRUE
			UNION ALL
			SELECT completed_at FROM calendar_events WHERE chat_id = $1 AND is_completed = TRUE
		) completed_items
		WHERE completed_at >= $2 AND completed_at < $3
		GROUP BY 1`, userID, from, to, b.config.Timezone.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := make(map[string]int)
	for rows.Next() {
		var date string
		var count int
		if err := rows.Scan(&date, &count); err != nil {
			return nil, err
		}
		counts[date] = count
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return counts, nil
}

type apiCompletedItem struct {
	ID          int64  `json:"id"`
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Subject     string `json:"subject,omitempty"`
	Deadline    string `json:"deadline,omitempty"`
	CompletedAt string `json:"completed_at"`
}

func (b *Bot) handleAnalyticsDay(w http.ResponseWriter, r *http.Request, userID int64) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	dateParam := strings.TrimSpace(r.URL.Query().Get("date"))
	day, err := time.ParseInLocation("2006-01-02", dateParam, b.config.Timezone)
	if err != nil || day.Format("2006-01-02") != dateParam {
		http.Error(w, "date must be in YYYY-MM-DD format", http.StatusBadRequest)
		return
	}
	end := day.AddDate(0, 0, 1)
	items := make([]apiCompletedItem, 0)
	rows, err := b.db.QueryContext(r.Context(), `
		SELECT h.id, h.subject, h.title, h.deadline, s.completed_at
		FROM homework h JOIN homework_status s ON s.homework_id = h.id
		WHERE h.chat_id = $1 AND s.is_completed = TRUE AND s.completed_at >= $2 AND s.completed_at < $3
		ORDER BY s.completed_at, h.id`, userID, day, end)
	if err != nil {
		log.Printf("get completed tasks for analytics day: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	for rows.Next() {
		var item apiCompletedItem
		var deadline, completedAt time.Time
		item.Kind = "task"
		if err := rows.Scan(&item.ID, &item.Subject, &item.Title, &deadline, &completedAt); err != nil {
			rows.Close()
			log.Printf("scan completed task for analytics day: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		item.Deadline = deadline.In(b.config.Timezone).Format("2006-01-02")
		item.CompletedAt = completedAt.In(b.config.Timezone).Format(time.RFC3339)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		log.Printf("iterate completed tasks for analytics day: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	rows.Close()
	eventRows, err := b.db.QueryContext(r.Context(), `
		SELECT id, title, completed_at FROM calendar_events
		WHERE chat_id = $1 AND is_completed = TRUE AND completed_at >= $2 AND completed_at < $3
		ORDER BY completed_at, id`, userID, day, end)
	if err != nil {
		log.Printf("get completed events for analytics day: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer eventRows.Close()
	for eventRows.Next() {
		var item apiCompletedItem
		var completedAt time.Time
		item.Kind = "event"
		if err := eventRows.Scan(&item.ID, &item.Title, &completedAt); err != nil {
			log.Printf("scan completed event for analytics day: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		item.CompletedAt = completedAt.In(b.config.Timezone).Format(time.RFC3339)
		items = append(items, item)
	}
	if err := eventRows.Err(); err != nil {
		log.Printf("iterate completed events for analytics day: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, items)
}

// apiSettings is the JSON shape for the mini app's reminder-time setting.
type apiSettings struct {
	ReminderTimes []string `json:"reminder_times"` // HH:MM, 24h
	Language      string   `json:"language"`
	DesignTheme   string   `json:"design_theme"`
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
	err := b.db.QueryRowContext(r.Context(),
		`SELECT array_to_json(reminder_times)::text, language, design_theme FROM user_settings WHERE chat_id = $1`, userID,
	).Scan(&timesJSON, &language, &theme)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Printf("get settings: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		timesJSON, language, theme = `["09:00:00"]`, telegramLanguageFromInitData(r.Header.Get("X-Telegram-Init-Data")), "classic"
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
	writeJSON(w, apiSettings{ReminderTimes: dbTimes, Language: language, DesignTheme: theme})
}

func (b *Bot) apiPutSettings(w http.ResponseWriter, r *http.Request, userID int64) {
	var req apiSettings
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if len(req.ReminderTimes) == 0 || len(req.ReminderTimes) > 8 {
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
	req.Language = strings.TrimSpace(req.Language)
	if req.Language != "" && !validLanguage(req.Language) {
		http.Error(w, "unsupported language", http.StatusBadRequest)
		return
	}
	req.DesignTheme = strings.TrimSpace(req.DesignTheme)
	if req.DesignTheme != "" && req.DesignTheme != "classic" && req.DesignTheme != "neon" {
		http.Error(w, "design_theme must be classic or neon", http.StatusBadRequest)
		return
	}
	language := req.Language
	theme := req.DesignTheme
	if language == "" || theme == "" {
		var currentLanguage, currentTheme string
		err := b.db.QueryRowContext(r.Context(), `SELECT language, design_theme FROM user_settings WHERE chat_id = $1`, userID).Scan(&currentLanguage, &currentTheme)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			log.Printf("get settings before update: %v", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		if errors.Is(err, sql.ErrNoRows) {
			currentLanguage, currentTheme = telegramLanguageFromInitData(r.Header.Get("X-Telegram-Init-Data")), "classic"
		}
		if language == "" {
			language = currentLanguage
		}
		if theme == "" {
			theme = currentTheme
		}
	}
	_, err := b.db.ExecContext(r.Context(), `
		INSERT INTO user_settings (chat_id, reminder_hour, reminder_minute, reminder_times, language, design_theme, updated_at)
		VALUES ($1, $2, $3, string_to_array($4, ',')::time[], $5, $6, now())
		ON CONFLICT (chat_id) DO UPDATE SET
			reminder_hour = $2, reminder_minute = $3,
			reminder_times = string_to_array($4, ',')::time[],
			language = $5, design_theme = $6, updated_at = now()`,
		userID, mustParseClock(times[0]), mustParseClockMinute(times[0]), strings.Join(times, ","), language, theme)
	if err != nil {
		log.Printf("put settings: %v", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, apiSettings{ReminderTimes: times, Language: language, DesignTheme: theme})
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
		MenuButton: menuButton{Type: "web_app", Text: "Задания", WebApp: &webAppInfo{URL: b.config.MiniAppURL}},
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
