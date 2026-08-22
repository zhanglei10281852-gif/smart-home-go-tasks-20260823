package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/app")
func TestSmartHomeReportAverageSingleDevice(t *testing.T){_,avg:=app.ReportTotals([]app.UsageRow{{Samples:1,AveragePower:40}});if avg!=40{t.Fatalf("average=%v",avg)}}
