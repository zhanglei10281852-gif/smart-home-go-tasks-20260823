package private
import("context";"testing";"log/slog";"github.com/zhanglei10281852-gif/smart-home-grid/internal/app";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/account";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/device")
func TestSmartHomePageAtEndIsEmpty(t *testing.T){r:=app.NewRegistry(slog.Default());ctx:=context.Background();_ = r.Store.CreateDevice(ctx,device.Device{ID:"a",HomeID:"h"});p,err:=r.Devices.Page(ctx,"h",1,10);if err!=nil{t.Fatal(err)};if len(p.Items)!=0{t.Fatalf("end page returned %d",len(p.Items))};_ = account.RoleOwner}
