package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInvalidColorSchemeRejectedBeforeDatabase(t *testing.T) {
	for _, value := range []string{"auto", "DARK", "sepia"} {
		t.Run(value, func(t *testing.T) {
			b := &Bot{}
			body := `{"reminder_times":["09:00"],"color_scheme":"` + value + `"}`
			r := httptest.NewRequest(http.MethodPut, "/api/settings", strings.NewReader(body))
			w := httptest.NewRecorder()
			b.apiPutSettings(w, r, 42)
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "color_scheme") {
				t.Fatalf("got %d %q, want color_scheme validation error", w.Code, w.Body.String())
			}
		})
	}
}
