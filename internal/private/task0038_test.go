package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/energy")
func TestSmartHomePrioritySelection(t *testing.T){got:=energy.SelectPriority([]energy.Limit{{Name:"a",Priority:2}},2);if len(got)!=1{t.Fatal("priority selection missed exact tier")}}
