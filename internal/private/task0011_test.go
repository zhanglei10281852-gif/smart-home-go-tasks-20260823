package private
import("context";"testing";"log/slog";"github.com/zhanglei10281852-gif/smart-home-grid/internal/app";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomeTelemetryRequiresSequence(t *testing.T){r:=app.NewRegistry(slog.Default());if err:=r.Devices.Ingest(context.Background(),device.Reading{DeviceID:"d",Sequence:0});err==nil{t.Fatal("zero sequence persisted")}}
