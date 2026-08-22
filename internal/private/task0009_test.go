package private
import("context";"testing";"log/slog";"github.com/zhanglei10281852-gif/smart-home-grid/internal/app")
func TestSmartHomeLogoutRevokesSession(t *testing.T){r:=app.NewRegistry(slog.Default());ctx:=context.Background();u,_:=r.Auth.Register(ctx,"logout@example.com","secret123");tok,_,_:=r.Auth.Login(ctx,u.Email,"secret123");_ = r.Auth.Logout(ctx,tok);if _,err:=r.Auth.Authenticate(ctx,tok);err==nil{t.Fatal("logged-out session remained usable")}}
