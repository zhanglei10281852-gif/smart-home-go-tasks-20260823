package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomeThermostatRejectsLightAction(t *testing.T){if device.CompatibleAction(device.KindThermostat,"on"){t.Fatal("thermostat accepted light action")}}
