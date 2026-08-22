package httpapi

import (
	"bytes"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/app"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/worker"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	h := New(app.NewRegistry(slog.Default()), worker.NewQueue(4), slog.Default())
	r := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("%d", w.Code)
	}
}
func TestRegisterHTTP(t *testing.T) {
	h := New(app.NewRegistry(slog.Default()), worker.NewQueue(4), slog.Default())
	r := httptest.NewRequest(http.MethodPost, "/v1/register", bytes.NewBufferString(`{"email":"x@example.com","password":"secret123"}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 201 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
}
