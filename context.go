package web

import "context"

// Context keys for request-scoped values. Middleware and handlers use the same contract.
type contextKey int

const (
	keyRequestID contextKey = iota
	keyUser
	keyValues
)

// SetRequestID stores the request ID in context.
func SetRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyRequestID, id)
}

// RequestID returns the request ID from context.
func RequestID(ctx context.Context) string {
	v, _ := ctx.Value(keyRequestID).(string)
	return v
}

// User is the type stored in context after auth. Must have ID() string.
type User interface {
	ID() string
}

// SetUser stores the current user in context (e.g. from auth middleware).
func SetUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, keyUser, u)
}

// UserFromContext returns the user from context.
func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(keyUser).(User)
	return u, ok
}

// Values holds arbitrary request-scoped key-value data.
type Values map[string]any

// SetValues stores a Values map in context.
func SetValues(ctx context.Context, m Values) context.Context {
	return context.WithValue(ctx, keyValues, m)
}

// GetValue returns a value by key from context.
func GetValue(ctx context.Context, key string) (any, bool) {
	v, ok := ctx.Value(keyValues).(Values)
	if !ok {
		return nil, false
	}
	val, ok := v[key]
	return val, ok
}
