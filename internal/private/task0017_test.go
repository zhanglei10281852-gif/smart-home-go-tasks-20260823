package private
import("context";"testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/scene")
func TestSmartHomeSceneExecutionHonorsCancellation(t *testing.T){ctx,cancel:=context.WithCancel(context.Background());cancel();if err:=(scene.SerialExecutor{}).Execute(ctx,scene.Scene{},[]scene.Step{{DeviceID:"d"}});err==nil{t.Fatal("cancelled scene continued")}}
