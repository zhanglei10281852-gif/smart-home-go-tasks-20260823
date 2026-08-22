package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomeThermostatCapabilities(t *testing.T){got:=device.RequiredCapabilities(device.KindThermostat);if len(got)!=2{t.Fatalf("capabilities=%v",got)}}
