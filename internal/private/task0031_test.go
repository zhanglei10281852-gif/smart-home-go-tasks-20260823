package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/app")
func TestSmartHomeActionCanonicalization(t *testing.T){if app.NormalizeAction("  TURN_ON ")!="turn_on"{t.Fatal("action was not canonicalized")}}
