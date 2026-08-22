package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/energy")
func TestSmartHomePolicyRequiresPositiveCapacity(t *testing.T){if (energy.Policy{HomeID:"h",Mode:energy.ModeBalanced,MaxPowerW:0}).Validate()==nil{t.Fatal("zero power policy accepted")}}
