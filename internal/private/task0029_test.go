package private
import("errors";"testing";"time";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/job")
func TestSmartHomeRetryStopsAtMaxAttempts(t *testing.T){j:=job.Job{MaxAttempts:1,Status:job.Running};j.Retry(time.Now(),errors.New("x"));j.Retry(time.Now(),errors.New("x"));if j.Status!=job.Dead{t.Fatalf("job still retryable: %s",j.Status)}}
