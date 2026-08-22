package private
import("context";"testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device";"github.com/zhanglei10281852-gif/smart-home-grid/internal/store")
func TestSmartHomeDeviceOptimisticLock(t *testing.T){s:=store.NewMemory();_ = s.CreateDevice(context.Background(),device.Device{ID:"d",Version:2});d,_:=s.Device(context.Background(),"d");if err:=s.UpdateDevice(context.Background(),d,1);err!=store.ErrConflict{t.Fatalf("stale update accepted: %v",err)}}
