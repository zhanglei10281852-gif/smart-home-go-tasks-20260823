package private
import("context";"testing";"time";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device";"github.com/zhanglei10281852-gif/smart-home-grid/internal/store")
func TestSmartHomeTelemetryEndExclusive(t *testing.T){s:=store.NewMemory();at:=time.Now();_ = s.RecordReading(context.Background(),device.Reading{DeviceID:"d",Sequence:1,RecordedAt:at});got,err:=s.Readings(context.Background(),"d",at.Add(-time.Minute),at);if err!=nil{t.Fatal(err)};if len(got)!=0{t.Fatalf("end-boundary sample leaked: %d",len(got))}}
