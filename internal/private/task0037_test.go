package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomeRetiredDeviceCannotPair(t *testing.T){if device.CanPair(device.Device{Status:device.StatusRetired}){t.Fatal("retired device was pairable")}}
