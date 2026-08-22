package private
import("context";"errors";"testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/store")
func TestSmartHomeTransactionPropagatesFailure(t *testing.T){s:=store.NewMemory();want:=errors.New("audit failed");if err:=s.WithTx(context.Background(),func(store.Store)error{return want});!errors.Is(err,want){t.Fatalf("transaction swallowed error: %v",err)}}
