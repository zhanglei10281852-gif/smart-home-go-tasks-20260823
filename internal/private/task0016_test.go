package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/scene")
func TestSmartHomeSceneMustRunBeforeCompletion(t *testing.T){s:=scene.Scene{Status:scene.Ready};if s.Transition(scene.Completed)==nil{t.Fatal("scene completed without execution")}}
