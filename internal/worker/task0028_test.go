package worker
import("context";"log/slog";"testing";"github.com/zhanglei10281852-gif/smart-home-grid/internal/app";"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/job")
func TestSmartHomeUnknownJobIsDeadLettered(t *testing.T){r:=app.NewRegistry(slog.Default());q:=NewQueue(1);j:=job.Job{ID:"j",Kind:"unknown",Payload:"x",MaxAttempts:1,Status:job.Running};q.process(context.Background(),r,j);jobs,_:=r.Store.Jobs(context.Background());if len(jobs)==0||jobs[0].Status!=job.Dead{t.Fatalf("unknown job status %#v",jobs)}}
