package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/app")
func TestSmartHomeReportFilterKeepsRequestedDevices(t *testing.T){r:=app.UsageReport{Rows:[]app.UsageRow{{DeviceID:"a"},{DeviceID:"b"}}};got:=app.FilterReport(r,map[string]bool{"a":true});if len(got.Rows)!=1||got.Rows[0].DeviceID!="a"{t.Fatalf("filtered rows=%#v",got.Rows)}}
