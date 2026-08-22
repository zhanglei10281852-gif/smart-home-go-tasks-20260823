package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomeDisabledDeviceCanResume(t *testing.T){if device.StatusTerminal(device.StatusDisabled){t.Fatal("disabled device marked terminal")}}
