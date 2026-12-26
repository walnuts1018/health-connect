package graph

import "context"

type callerAuth struct {
	isOwner bool
	roles   map[string]struct{}
}

type callerAuthKey struct{}

func WithCallerRoles(ctx context.Context, isOwner bool, roles map[string]struct{}) context.Context {
	return context.WithValue(ctx, callerAuthKey{}, callerAuth{
		isOwner: isOwner,
		roles:   roles,
	})
}

func CanQueryField(ctx context.Context, fieldName string) bool {
	auth, ok := ctx.Value(callerAuthKey{}).(callerAuth)
	if !ok || auth.isOwner || fieldName == "__typename" {
		return true
	}
	_, allowed := auth.roles["read:"+fieldName]
	return allowed
}
