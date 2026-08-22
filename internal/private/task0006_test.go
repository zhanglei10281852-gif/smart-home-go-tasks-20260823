package private
import("context";"testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/energy")
func TestSmartHomePlanHonorsPowerCap(t *testing.T){p:=energy.Policy{HomeID:"h",Mode:energy.ModeBalanced,MaxPowerW:100};got,err:=energy.GreedyOptimizer{}.Plan(context.Background(),p,[]energy.ScheduleItem{{DeviceID:"a",PowerW:100},{DeviceID:"b",PowerW:1}});if err!=nil{t.Fatal(err)};if len(got)!=1{t.Fatalf("planned %d items above cap",len(got))}}
