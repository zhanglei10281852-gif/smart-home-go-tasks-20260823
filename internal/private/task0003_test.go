package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomePairedDeviceCannotDisable(t *testing.T){d:=device.Device{Status:device.StatusPaired};if d.Transition(device.StatusDisabled)==nil{t.Fatal("paired device bypassed enable state")}}
