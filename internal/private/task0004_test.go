package private
import("testing";"time";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomeTelemetryWindowBounded(t *testing.T){now:=time.Now();w:=device.TelemetryWindow{Since:now,Until:now.Add(25*time.Hour)};if w.Validate()==nil{t.Fatal("telemetry query exceeded one-day retention window")}}
