package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomeCommandIdempotencyKeyMinimum(t *testing.T){if err:=device.ValidateCommand(device.Command{DeviceID:"d",Action:"on",IdempotencyKey:"x"});err==nil{t.Fatal("weak idempotency key accepted")}}
