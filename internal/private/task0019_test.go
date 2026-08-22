package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/energy")
func TestSmartHomeLimitBoundsOrdered(t *testing.T){if (energy.Limit{Name:"night",Lower:10,Upper:2}).Validate()==nil{t.Fatal("inverted limit accepted")}}
