package graph

import "context"

type heartReaderOnlyKey struct{}

func WithHeartReaderOnly(ctx context.Context) context.Context {
	return context.WithValue(ctx, heartReaderOnlyKey{}, true)
}

func IsHeartReaderOnly(ctx context.Context) bool {
	v, ok := ctx.Value(heartReaderOnlyKey{}).(bool)
	return ok && v
}
