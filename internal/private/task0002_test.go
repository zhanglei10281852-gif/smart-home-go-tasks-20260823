package private

import("testing";"time";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/account")

func TestSmartHomeExpiredSessionRejected(t *testing.T){now:=time.Date(2026,1,1,0,0,0,0,time.UTC);s:=account.Session{ExpiresAt:now.Add(-time.Minute)};if s.Active(now){t.Fatal("expired session remained active")}}
