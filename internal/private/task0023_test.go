package private
import("testing";"time";"github.com/zhanglei10281852-gif/smart-home-grid/internal/app";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomeReadingsChronological(t *testing.T){old:=time.Now().Add(-time.Hour);newer:=old.Add(time.Hour);got:=app.SortReadings([]device.Reading{{RecordedAt:newer},{RecordedAt:old}});if !got[0].RecordedAt.Equal(old){t.Fatal("readings sorted newest-first")}}
