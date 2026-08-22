package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/energy")
func TestSmartHomePowerClampNeverNegative(t *testing.T){if energy.ClampPower(-2,100)<0{t.Fatal("negative power escaped clamp")}}
