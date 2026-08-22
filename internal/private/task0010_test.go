package private
import("context";"testing";"log/slog";"github.com/zhanglei10281852-gif/smart-home-grid/internal/app";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/account")
func TestSmartHomeDisabledAccountRejected(t *testing.T){r:=app.NewRegistry(slog.Default());ctx:=context.Background();u,_:=r.Auth.Register(ctx,"disabled@example.com","secret123");u.Disabled=true;_ = r.Store.CreateUser(ctx,u);if _,_,err:=r.Auth.Login(ctx,u.Email,"secret123");err==nil{t.Fatal("disabled account authenticated")};_ = account.RoleOwner}
