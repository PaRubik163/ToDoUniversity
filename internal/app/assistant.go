package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"homework-reminder-bot/internal/assistant"
)

func (b *Bot) handleAssistant(w http.ResponseWriter, r *http.Request, user int64) {
	ctx := r.Context()
	a := b.assistant
	path := strings.TrimPrefix(r.URL.Path, "/api/assistant")
	var err error
	switch r.Method + " " + path {
	case "GET ":
		var d assistant.Dashboard
		d, err = a.Dashboard(ctx, user)
		if err == nil {
			writeJSON(w, d)
			return
		}
	case "POST /work":
		var v assistant.Work
		if !decodeAssistant(w, r, &v) {
			return
		}
		err = a.Work(ctx, user, v)
	case "PUT /task":
		var v assistant.Metadata
		if !decodeAssistant(w, r, &v) {
			return
		}
		err = a.SetTask(ctx, user, v)
	case "PUT /settings":
		var v assistant.Settings
		if !decodeAssistant(w, r, &v) {
			return
		}
		err = a.SaveSettings(ctx, user, v)
	case "PUT /memory", "DELETE /memory":
		var v assistant.Memory
		if !decodeAssistant(w, r, &v) {
			return
		}
		err = a.Remember(ctx, user, v, r.Method == http.MethodDelete)
	case "POST /decision":
		var v assistant.Decision
		if !decodeAssistant(w, r, &v) {
			return
		}
		err = a.Decide(ctx, user, v)
	case "POST /analyze":
		err = a.Analyze(ctx, user)
	case "POST /explain":
		var v struct {
			ID int64 `json:"id"`
		}
		if !decodeAssistant(w, r, &v) {
			return
		}
		var explanation string
		explanation, err = a.Explain(ctx, user, v.ID, string(b.chatLanguage(ctx, user, "en")))
		if err == nil {
			writeJSON(w, map[string]string{"explanation": explanation})
			return
		}
	default:
		http.NotFound(w, r)
		return
	}
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, assistant.ErrInvalid):
		http.Error(w, "invalid input", 400)
	case errors.Is(err, assistant.ErrConflict):
		http.Error(w, "schedule or task state changed", 409)
	case errors.Is(err, assistant.ErrMissing):
		http.NotFound(w, r)
	default:
		http.Error(w, "assistant unavailable", 500)
	}
}
func decodeAssistant(w http.ResponseWriter, r *http.Request, dst any) bool {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16384))
	if err != nil || assistant.Decode(data, dst) != nil {
		http.Error(w, "invalid request", 400)
		return false
	}
	return true
}

func assistantHelp(lang botLanguage) string {
	return lang.pick("/assistant — задачи и рекомендации\n/work ID — управление таймером\n/time ID минуты — добавить время\n/choose ID ГГГГ-ММ-ДД ЧЧ:ММ — другое время\n/reject ID причина — отклонить", "/assistant — tasks and suggestions\n/work ID — timer\n/time ID minutes — log time\n/choose ID YYYY-MM-DD HH:MM — reschedule\n/reject ID reason — decline")
}
func (b *Bot) assistantCommand(ctx context.Context, msg *Message, lang botLanguage) (bool, error) {
	args := strings.Fields(msg.Text)
	user := msg.Chat.ID
	send := func(text string) (bool, error) { return true, b.sendMessage(ctx, user, text) }
	switch args[0] {
	case "/assistant":
		d, err := b.assistant.Dashboard(ctx, user)
		if err != nil {
			return true, err
		}
		var out strings.Builder
		for _, t := range d.Tasks {
			if t.Completed {
				continue
			}
			fmt.Fprintf(&out, "/work %d · %s · %d/%d min\n", t.ID, t.Title, t.Actual, t.Estimate)
			if out.Len() > 2400 {
				break
			}
		}
		if out.Len() == 0 {
			out.WriteString(lang.pick("Нет открытых задач.", "No open tasks."))
		}
		if _, err = send(out.String()); err != nil {
			return true, err
		}
		for _, r := range d.History {
			if r.Status == "pending" && r.Start.After(time.Now()) {
				return true, b.notifyAssistant(ctx, user, r)
			}
		}
		return true, nil
	case "/work", "/time", "/choose", "/reject":
	default:
		return false, nil
	}
	if len(args) < 2 {
		return send(assistantHelp(lang))
	}
	id, err := strconv.ParseInt(args[1], 10, 64)
	if err != nil || id < 1 {
		return send(assistantHelp(lang))
	}
	switch args[0] {
	case "/time":
		if len(args) != 3 {
			return send(assistantHelp(lang))
		}
		minutes, e := strconv.Atoi(args[2])
		if e != nil {
			return send(assistantHelp(lang))
		}
		err = b.assistant.Work(ctx, user, assistant.Work{Task: id, Action: "manual", Minutes: minutes, Key: fmt.Sprintf("tg:%d", msg.MessageID)})
	case "/choose":
		if len(args) != 4 {
			return send(assistantHelp(lang))
		}
		err = b.assistant.Decide(ctx, user, assistant.Decision{ID: id, Action: "chosen", Time: args[2] + "T" + args[3]})
	case "/reject":
		err = b.assistant.Decide(ctx, user, assistant.Decision{ID: id, Action: "rejected", Reason: strings.Join(args[2:], " ")})
	case "/work":
		d, e := b.assistant.Dashboard(ctx, user)
		if e != nil {
			return true, e
		}
		for _, t := range d.Tasks {
			if t.ID != id {
				continue
			}
			status := fmt.Sprintf("%s\n%d / %d min\n/time %d %s", t.Title, t.Actual, t.Estimate, id, lang.pick("минуты", "minutes"))
			if t.Completed {
				return send(status)
			}
			label, action := lang.pick("Начать", "Start"), "start"
			if t.Running {
				label, action = lang.pick("Пауза", "Pause"), "pause"
			} else if t.Started {
				label, action = lang.pick("Продолжить", "Resume"), "resume"
			}
			return true, b.sendKeyboard(ctx, user, status, assistantKeyboard(id, []string{label, lang.pick("Завершить", "Finish")}, []string{action, "finish"}))
		}
		err = assistant.ErrMissing
	}
	return true, b.assistantResult(ctx, user, lang, err)
}
func (b *Bot) assistantResult(ctx context.Context, user int64, lang botLanguage, err error) error {
	if err != nil {
		return b.sendMessage(ctx, user, lang.pick("Проверьте время, состояние задачи и доступность в разделе «ИИ-ассистент».", "Check the time, task status and availability in the AI assistant."))
	}
	return b.sendMessage(ctx, user, lang.pick("Сохранено.", "Saved."))
}
func assistantKeyboard(id int64, labels, actions []string) string {
	var rows [][]map[string]string
	for i, label := range labels {
		if i%2 == 0 {
			rows = append(rows, nil)
		}
		rows[i/2] = append(rows[i/2], map[string]string{"text": label, "callback_data": fmt.Sprintf("ai-%s:%d", actions[i], id)})
	}
	data, _ := json.Marshal(map[string]any{"inline_keyboard": rows})
	return string(data)
}
func (b *Bot) notifyAssistant(ctx context.Context, user int64, r assistant.Recommendation) error {
	lang := b.chatLanguage(ctx, user, "en")
	text := lang.pick("🧠 Персональный ассистент", "🧠 Personal assistant") + "\n" + r.Explanation + "\n" + r.Start.Format("02.01 15:04") + "–" + r.End.Format("15:04") + " · " + b.config.Timezone.String()
	return b.sendKeyboard(ctx, user, text, assistantKeyboard(r.ID, []string{lang.pick("✅ Принять", "✅ Accept"), lang.pick("❌ Отклонить", "❌ Decline"), lang.pick("🕐 Выбрать другое время", "🕐 Choose time"), lang.pick("💬 Почему именно так?", "💬 Why?")}, []string{"accepted", "rejected", "choose", "why"}))
}
func (b *Bot) assistantButton(ctx context.Context, user int64, lang botLanguage, action string, id int64, callbackID string) error {
	action = strings.TrimPrefix(action, "ai-")
	switch action {
	case "accepted", "rejected":
		return b.assistantResult(ctx, user, lang, b.assistant.Decide(ctx, user, assistant.Decision{ID: id, Action: action}))
	case "why":
		note, err := b.assistant.Explain(ctx, user, id, string(lang))
		if err != nil {
			return b.assistantResult(ctx, user, lang, err)
		}
		return b.sendMessage(ctx, user, note)
	case "choose":
		d, err := b.assistant.Dashboard(ctx, user)
		if err != nil {
			return err
		}
		for _, r := range d.History {
			if r.ID != id {
				continue
			}
			return b.sendMessage(ctx, user, fmt.Sprintf("/choose %d %s", id, lang.pick("ГГГГ-ММ-ДД ЧЧ:ММ", "YYYY-MM-DD HH:MM")))
		}
		return b.assistantResult(ctx, user, lang, assistant.ErrMissing)
	case "start", "pause", "resume", "finish":
		return b.assistantResult(ctx, user, lang, b.assistant.Work(ctx, user, assistant.Work{Task: id, Action: action, Key: "button:" + callbackID}))
	}
	return nil
}
