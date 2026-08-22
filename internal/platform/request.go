package platform

import "context"

type requestKey struct{}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestKey{}, id)
}
func RequestID(ctx context.Context) string { v, _ := ctx.Value(requestKey{}).(string); return v }
