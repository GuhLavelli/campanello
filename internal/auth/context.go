package auth

import "context"

type ctxKey int

const userCtxKey ctxKey = iota

type AuthenticatedUser struct {
	ID    int64
	Email string
}

func withUser(ctx context.Context, u AuthenticatedUser) context.Context {
	return context.WithValue(ctx, userCtxKey, u)
}

func UserFromContext(ctx context.Context) (AuthenticatedUser, bool) {
	u, ok := ctx.Value(userCtxKey).(AuthenticatedUser)
	return u, ok
}
