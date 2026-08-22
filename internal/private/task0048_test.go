package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/app")
func TestSmartHomeReportAverageUsesAllDevices(t *testing.T){_,avg:=app.ReportTotals([]app.UsageRow{{AveragePower:20},{AveragePower:40}});if avg!=30{t.Fatalf("average=%v",avg)}}
