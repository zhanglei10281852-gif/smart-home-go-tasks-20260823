package httpapi

import (
	"encoding/json"
	"github.com/google/uuid"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/app"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/account"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/worker"
	"log/slog"
	"net/http"
	"strings"
)

type Server struct {
	r   *app.Registry
	q   *worker.Queue
	log *slog.Logger
}

func New(r *app.Registry, q *worker.Queue, l *slog.Logger) http.Handler {
	s := &Server{r: r, q: q, log: l}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/readyz", s.ready)
	mux.HandleFunc("/v1/register", s.register)
	mux.HandleFunc("/v1/login", s.login)
	mux.HandleFunc("/v1/logout", s.logout)
	mux.HandleFunc("/v1/devices/pair", s.pair)
	mux.HandleFunc("/v1/devices/", s.deviceAction)
	return requestID(recoverer(mux, s.log))
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
func (s *Server) ready(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ready"})
}
func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid_json"})
		return
	}
	u, err := s.r.Auth.Register(r.Context(), in.Email, in.Password)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, map[string]any{"id": u.ID, "email": u.Email})
}
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid_json"})
		return
	}
	token, u, err := s.r.Auth.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		writeJSON(w, 401, map[string]string{"error": "unauthenticated"})
		return
	}
	writeJSON(w, 200, map[string]any{"token": token, "user_id": u.ID})
}
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	_ = s.r.Auth.Logout(r.Context(), bearer(r))
	writeJSON(w, 204, nil)
}
func bearer(r *http.Request) string {
	v := r.Header.Get("authorization")
	return strings.TrimSpace(strings.TrimPrefix(v, "Bearer "))
}
func (s *Server) pair(w http.ResponseWriter, r *http.Request) {
	session, err := s.r.Auth.Authenticate(r.Context(), bearer(r))
	if err != nil {
		writeJSON(w, 401, map[string]string{"error": "unauthenticated"})
		return
	}
	var in struct {
		HomeID, RoomID, Name, Vendor, ExternalID string
		Kind                                     string
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid_json"})
		return
	}
	d := device.Device{HomeID: in.HomeID, RoomID: in.RoomID, Name: in.Name, Vendor: in.Vendor, ExternalID: in.ExternalID, Kind: device.Kind(in.Kind)}
	if err := s.r.RequireRole(r.Context(), in.HomeID, session.UserID, account.RoleOwner, account.RoleTechnician); err != nil {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	if err := s.r.Devices.Pair(r.Context(), d, session.UserID, r.Header.Get("x-request-id")); err != nil {
		writeJSON(w, 409, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, map[string]string{"status": "paired"})
}
func (s *Server) deviceAction(w http.ResponseWriter, r *http.Request) {
	session, err := s.r.Auth.Authenticate(r.Context(), bearer(r))
	if err != nil {
		writeJSON(w, 401, map[string]string{"error": "unauthenticated"})
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		writeJSON(w, 404, nil)
		return
	}
	id := parts[2]
	result, err := s.r.Devices.Command(r.Context(), id, r.Method, r.Header.Get("idempotency-key"), session.UserID, r.Header.Get("x-request-id"))
	if err != nil {
		writeJSON(w, 409, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, result)
}
func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-request-id") == "" {
			r.Header.Set("x-request-id", "req-"+uuid.NewString())
		}
		next.ServeHTTP(w, r)
	})
}
func recoverer(next http.Handler, l *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				l.Error("panic recovered", "value", v)
				writeJSON(w, 500, map[string]string{"error": "internal"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}
