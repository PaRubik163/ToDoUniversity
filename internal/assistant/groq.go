package assistant

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
	"homework-reminder-bot/internal/config"
)

type cached struct {
	answer []byte
	until  time.Time
}
type Groq struct {
	cfg          config.Config
	db           *sql.DB
	client       *http.Client
	mu           sync.Mutex
	cache        map[[32]byte]cached
	group        singleflight.Group
	failures     int
	blockedUntil time.Time
}

func NewGroq(db *sql.DB, cfg config.Config) AIProvider {
	if !cfg.AIEnabled || cfg.GroqKey == "" {
		return nil
	}
	switch cfg.GroqModel {
	case "openai/gpt-oss-20b", "openai/gpt-oss-120b":
	default:
		return nil
	}
	return &Groq{cfg: cfg, db: db, client: &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, cache: make(map[[32]byte]cached)}
}

func (g *Groq) reserve(ctx context.Context, user int64, amount int, day string) error {
	tx, err := g.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(391423,1)"); err != nil {
		return err
	}
	var total, tokens, own int64
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(sum(requests),0),COALESCE(sum(tokens),0),COALESCE(sum(requests) FILTER(WHERE chat_id=$2),0)
 FROM assistant_usage WHERE day=$1`, day, user).Scan(&total, &tokens, &own)
	if err != nil {
		return err
	}
	if total >= int64(g.cfg.AIRequestLimit) || own >= int64(g.cfg.AIUserLimit) || tokens+int64(amount) > int64(g.cfg.AITokenLimit) {
		return ErrUnavailable
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO assistant_usage(day,chat_id,requests,tokens) VALUES($1,$2,1,$3)
 ON CONFLICT(day,chat_id) DO UPDATE SET requests=assistant_usage.requests+1,tokens=assistant_usage.tokens+$3`, day, user, amount)
	if err != nil {
		return err
	}
	return tx.Commit()
}
func (g *Groq) Complete(ctx context.Context, user int64, system string, data any, maxTokens int) ([]byte, error) {
	payload, err := json.Marshal(data)
	if err != nil || len(payload) > 10000 || maxTokens < 1 || maxTokens > 2000 {
		return nil, ErrInvalid
	}
	body, err := json.Marshal(map[string]any{
		"model": g.cfg.GroqModel, "response_format": map[string]string{"type": "json_object"},
		"max_completion_tokens": maxTokens, "reasoning_effort": "low", "temperature": 0,
		"messages": []map[string]string{{"role": "system", "content": system}, {"role": "user", "content": string(payload)}},
	})
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256(append([]byte(strconv.FormatInt(user, 10)), body...))
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	result := g.group.DoChan(string(hash[:]), func() (any, error) {
		g.mu.Lock()
		item := g.cache[hash]
		now := time.Now()
		blocked := now.Before(g.blockedUntil)
		g.mu.Unlock()
		if now.Before(item.until) {
			return item.answer, nil
		}
		if blocked {
			return nil, ErrUnavailable
		}
		day := now.UTC().Format(time.DateOnly)
		reserved := len(payload) + len(system) + 256 + maxTokens
		if err := g.reserve(ctx, user, reserved, day); err != nil {
			return nil, ErrUnavailable
		}
		answer, usage, retry, err := g.call(ctx, body)
		g.mu.Lock()
		if err != nil {
			g.failures++
			if retry > 0 || g.failures >= 3 {
				delay := time.Second * time.Duration(1<<min(9, g.failures))
				g.blockedUntil = time.Now().Add(max(delay, retry))
			}
			g.mu.Unlock()
			return nil, ErrUnavailable
		}
		g.failures = 0
		if len(g.cache) >= 256 {
			clear(g.cache)
		}
		g.cache[hash] = cached{answer, time.Now().Add(15 * time.Minute)}
		g.mu.Unlock()
		if usage > 0 {
			_, _ = g.db.ExecContext(ctx, "UPDATE assistant_usage SET tokens=tokens-$3+$4,reported=reported+$4 WHERE day=$1 AND chat_id=$2", day, user, reserved, usage)
		}
		return answer, nil
	})
	select {
	case <-ctx.Done():
		return nil, ErrUnavailable
	case v := <-result:
		if v.Err != nil {
			return nil, v.Err
		}
		return v.Val.([]byte), nil
	}
}

func (g *Groq) call(ctx context.Context, body []byte) ([]byte, int, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, 0, 0, ErrUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+g.cfg.GroqKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.client.Do(req)
	if err != nil {
		return nil, 0, 0, ErrUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == 429 {
		header := resp.Header.Get("Retry-After")
		seconds, _ := strconv.Atoi(header)
		if at, err := http.ParseTime(header); err == nil {
			seconds = int(time.Until(at).Seconds()) + 1
		}
		return nil, 0, time.Duration(max(1, min(86400, seconds))) * time.Second, ErrUnavailable
	}
	if resp.StatusCode != 200 {
		return nil, 0, 0, ErrUnavailable
	}
	var result struct {
		Choices []struct {
			Finish  string `json:"finish_reason"`
			Message struct{ Content string }
		}
		Usage struct {
			Total int `json:"total_tokens"`
		}
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&result) != nil || len(result.Choices) != 1 || result.Choices[0].Finish != "stop" || result.Usage.Total < 0 || result.Usage.Total > 100000 {
		return nil, 0, 0, ErrUnavailable
	}
	answer := []byte(result.Choices[0].Message.Content)
	if !json.Valid(answer) {
		return nil, 0, 0, ErrUnavailable
	}
	return answer, result.Usage.Total, 0, nil
}
