package private
import("context";"testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/automation")
func TestSmartHomePausedAutomationDoesNotEmitActions(t *testing.T){a:=automation.Automation{HomeID:"h",Status:automation.Paused,ActionType:"turn_on"};got,err:=automation.RuleEvaluator{}.Evaluate(context.Background(),a,automation.Event{HomeID:"h",DeviceID:"d"});if err!=nil||len(got)!=0{t.Fatalf("paused rule emitted %#v err=%v",got,err)}}
