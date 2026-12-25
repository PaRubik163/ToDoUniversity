package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"homework-reminder-bot/internal/config"
	"homework-reminder-bot/internal/service"
)

func TestAssistantRequiresAuth(t *testing.T) {
	b := &Bot{}
	route := b.withAuth(b.handleAssistant, nil, service.NewAuthService(nil, "test"))
	for _, header := range []string{"", "Bearer invalid"} {
		r := httptest.NewRequest(http.MethodGet, "/api/assistant", nil)
		r.Header.Set("Authorization", header)
		w := httptest.NewRecorder()
		route(w, r)
		if w.Code != http.StatusUnauthorized {
			t.Fatal(w.Code)
		}
	}
}

func TestAssistantRejectsOwnerInBody(t *testing.T) {
	b := &Bot{}
	w := httptest.NewRecorder()
	b.handleAssistant(w, httptest.NewRequest(http.MethodPost, "/api/assistant/work", strings.NewReader(`{"chat_id":3,"task":1,"action":"finish","key":"a"}`)), 7)
	if w.Code != http.StatusBadRequest {
		t.Fatal(w.Code)
	}
}

func TestAssistantKeyboard(t *testing.T) {
	var body struct {
		Keyboard [][]map[string]string `json:"inline_keyboard"`
	}
	b := &Bot{config: config.Config{Timezone: time.UTC}}
	b.client = &http.Client{Transport: draftTransport(func(r *http.Request) (*http.Response, error) {
		if r.FormValue("chat_id") != "7" {
			t.Fatal("wrong recipient")
		}
		if err := json.Unmarshal([]byte(r.FormValue("reply_markup")), &body); err != nil {
			t.Fatal(err)
		}
		return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
	})}
	markup := assistantKeyboard(42, []string{"accept", "decline", "change", "why"}, []string{"accepted", "rejected", "choose", "why"})
	if err := b.sendKeyboard(context.Background(), 7, "test", markup); err != nil {
		t.Fatal(err)
	}
	if len(body.Keyboard) != 2 || body.Keyboard[0][0]["callback_data"] != "ai-accepted:42" || body.Keyboard[1][1]["callback_data"] != "ai-why:42" {
		t.Fatal(body)
	}
	q := &draftCallback{Data: "ai-accepted:42", Message: &Message{}}
	q.Message.Chat.Type = "private"
	q.Message.Chat.ID = 7
	q.From.ID = 8
	if err := b.handleDraftButton(context.Background(), q); err != nil {
		t.Fatal(err)
	}
}

func TestDraftModelValidation(t *testing.T) {
	for _, raw := range []string{`{"action":"complete","target":1,"sql":"DELETE"}`, `{"action":"create","target":1}`, `{"action":"delete","target":5}`, `{"action":"complete","target":1,"title":"other"}`} {
		if _, err := decodeTaskCommand([]byte(raw), []taskCandidate{{Title: "test"}}); err == nil {
			t.Fatal(raw)
		}
	}
}
