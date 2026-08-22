package private
import("testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomeDeviceVersionRequired(t *testing.T){d:=device.Device{ID:"d",HomeID:"h",Name:"Lamp",Vendor:"Acme",ExternalID:"x",Kind:device.KindLight,Status:device.StatusPaired};if err:=device.ValidateDevice(d);err==nil{t.Fatal("zero version accepted")}}
