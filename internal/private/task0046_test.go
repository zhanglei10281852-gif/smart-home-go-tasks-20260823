package private
import("strings";"testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomeIdentifiersBounded(t *testing.T){if err:=device.ValidateID(strings.Repeat("x",129));err==nil{t.Fatal("oversized identifier accepted")}}
