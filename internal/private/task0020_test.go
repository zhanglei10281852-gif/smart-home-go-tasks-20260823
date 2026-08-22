package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/energy")
func TestSmartHomeScheduleDetectsSameDeviceOverlap(t *testing.T){items:=[]energy.ScheduleItem{{DeviceID:"lamp",StartMinute:10,Duration:30},{DeviceID:"lamp",StartMinute:20,Duration:10}};if !energy.AnyOverlap(items){t.Fatal("overlapping commands were not detected")}}
