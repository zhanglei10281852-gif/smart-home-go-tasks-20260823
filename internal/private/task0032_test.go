package private
import("testing";"time";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomeWindowRetention(t *testing.T){n:=time.Now();if device.ValidateWindowBounds(n,n.Add(25*time.Hour))==nil{t.Fatal("window exceeded retention")}}
