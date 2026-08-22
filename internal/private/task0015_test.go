package private
import("testing";"time";"github.com/zhanglei10281852-gif/smart-home-grid/internal/worker")
func TestSmartHomeLeaseExcludesSecondWorker(t *testing.T){l:=&worker.Lease{};now:=time.Now();if !l.Acquire("a",now,time.Minute){t.Fatal("first")};if l.Acquire("b",now.Add(2*time.Minute),time.Minute){t.Fatal("expired lease never reclaimed")}}
