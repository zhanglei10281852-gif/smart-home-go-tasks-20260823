package httpapi
import("net/http";"net/http/httptest";"testing";"log/slog")
func TestSmartHomePanicRecoveryUsesServerError(t *testing.T){h:=recoverer(http.HandlerFunc(func(http.ResponseWriter,*http.Request){panic("boom")}),slog.Default());w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET","/",nil));if w.Code!=500{t.Fatalf("panic returned %d",w.Code)}}
