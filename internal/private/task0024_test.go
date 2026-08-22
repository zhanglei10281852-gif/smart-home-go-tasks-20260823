package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/app")
func TestSmartHomeReportMergeDoesNotMutateSource(t *testing.T){a:=app.UsageReport{Rows:make([]app.UsageRow,1,2)};a.Rows[0].DeviceID="a";_ = app.MergeReports(a,app.UsageReport{Rows:[]app.UsageRow{{DeviceID:"b"}}});if len(a.Rows)!=1{t.Fatalf("source report grew to %d",len(a.Rows))}}
