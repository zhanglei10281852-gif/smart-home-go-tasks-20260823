package app

import (
	"context"
	"github.com/zhanglei10281852-gif/smart-home-grid/internal/domain/scene"
)

type SceneService struct {
	r    *Registry
	exec scene.Executor
}

func NewSceneService(r *Registry) *SceneService {
	return &SceneService{r: r, exec: scene.SerialExecutor{}}
}
func (s *SceneService) Run(ctx context.Context, x scene.Scene, steps []scene.Step) error {
	if err := x.Transition(scene.Running); err != nil {
		return err
	}
	return s.exec.Execute(ctx, x, steps)
}
