package httpapi
import("net/http/httptest";"testing")
func TestSmartHomeDeleteReturnsNoContent(t *testing.T){w:=httptest.NewRecorder();writeNoContent(w);if w.Code!=204{t.Fatalf("status=%d",w.Code)}}
