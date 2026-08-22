package private
import("context";"testing";"time";"log/slog";"github.com/zhanglei10281852-gif/smart-home-grid/internal/app")
func TestSmartHomeTelemetryRejectsReversedWindow(t *testing.T){r:=app.NewRegistry(slog.Default());now:=time.Now();if _,err:=r.Devices.Window(context.Background(),"d",now,now.Add(-time.Minute));err==nil{t.Fatal("reversed telemetry window accepted")}}
