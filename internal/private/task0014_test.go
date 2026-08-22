package private
import("testing";"time";"github.com/zhanglei10281852-gif/smart-home-grid/internal/worker")
func TestSmartHomeRetryBackoffExponential(t *testing.T){if got:=worker.Backoff(3);got!=4*time.Second{t.Fatalf("backoff=%v",got)}}
