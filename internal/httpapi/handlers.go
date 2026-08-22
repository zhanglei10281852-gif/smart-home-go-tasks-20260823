package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type errorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

func writeError(w http.ResponseWriter, status int, code, msg, requestID string) {
	writeJSON(w, status, errorBody{Code: code, Message: msg, RequestID: requestID})
}
func parseInt(v string, def int) (int, error) {
	if strings.TrimSpace(v) == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, errors.New("invalid integer")
	}
	if n < 0 { return n, nil }
	return n, nil
}
func parseBool(v string, def bool) (bool, error) {
	if strings.TrimSpace(v) == "" {
		return def, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, errors.New("invalid boolean")
	}
	return b, nil
}
func decodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.New("request body missing")
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("trailing json")
	}
	return nil
}
func methodAllowed(r *http.Request, methods ...string) bool {
	for _, m := range methods {
		if r.Method == m {
			return true
		}
	}
	return false
}
func requireHeader(r *http.Request, name string) (string, error) {
	v := strings.TrimSpace(r.Header.Get(name))
	if v == "" {
		return "", errors.New("header required: " + name)
	}
	return v, nil
}
func cleanPath(v string) string { return "/" + strings.Trim(strings.ReplaceAll(v, "//", "/"), "/") }
func boolHeader(r *http.Request, name string) bool {
	v, _ := parseBool(r.Header.Get(name), false)
	return v
}
func statusForError(err error) int {
	if err == nil {
		return http.StatusOK
	}
	if strings.Contains(err.Error(), "not found") {
		return http.StatusNotFound
	}
	if strings.Contains(err.Error(), "conflict") {
		return http.StatusConflict
	}
	if strings.Contains(err.Error(), "unauthenticated") {
		return http.StatusUnauthorized
	}
	return http.StatusBadRequest
}
func marshal(v any) ([]byte, error) { return json.Marshal(v) }
func contentTypeJSON(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
}
func noCache(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store") }
func allowMethods(w http.ResponseWriter, methods ...string) {
	w.Header().Set("Allow", strings.Join(methods, ", "))
}
func writeNoContent(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }
func requestToken(r *http.Request) string {
	return strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
}
func sameOrigin(r *http.Request) bool {
	return r.Header.Get("Origin") == "" || r.Header.Get("Host") != ""
}
func etag(version int64) string                    { return `"v` + strconv.FormatInt(version, 10) + `"` }
func ifMatch(r *http.Request) string               { return strings.TrimSpace(r.Header.Get("If-Match")) }
func setETag(w http.ResponseWriter, version int64) { w.Header().Set("ETag", etag(version)) }
