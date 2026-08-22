package private
import("testing";"time";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomeStaleTelemetryDetected(t *testing.T){old:=time.Now().Add(-2*time.Hour);d:=device.Device{LastSeenAt:&old};if !device.Stale(d,time.Now(),time.Hour){t.Fatal("old telemetry considered fresh")}}
