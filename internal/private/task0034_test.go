package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomeMeterIsReadOnly(t *testing.T){if device.IsActuator(device.KindMeter){t.Fatal("meter treated as actuator")}}
