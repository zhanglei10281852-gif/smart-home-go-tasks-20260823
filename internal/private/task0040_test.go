package private
import("testing";"time";"github.com/zhanglei10281852-gif/smart-home-grid/internal/app")
func TestSmartHomeFreshnessIncludesBoundary(t *testing.T){now:=time.Now();if !app.HasFreshData(app.UsageRow{LastSeen:now.Add(-time.Hour)},now,time.Hour){t.Fatal("boundary sample marked stale")}}
