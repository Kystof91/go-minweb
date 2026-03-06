package web

import "context"

// Ключи стандартного контекста запроса.
// Middleware и handlers могут опираться на один контракт.
type contextKey int

const (
	keyRequestID contextKey = iota
	keyUser
	keyValues
)

// SetRequestID сохраняет ID запроса в контексте (для логов и трейсинга).
func SetRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyRequestID, id)
}

// RequestID возвращает ID запроса из контекста.
func RequestID(ctx context.Context) string {
	v, _ := ctx.Value(keyRequestID).(string)
	return v
}

// User — тип пользователя в контексте (минимальный контракт).
type User interface {
	ID() string
}

// SetUser сохраняет текущего пользователя в контексте (после auth middleware).
func SetUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, keyUser, u)
}

// UserFromContext возвращает пользователя из контекста.
func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(keyUser).(User)
	return u, ok
}

// Values — произвольные данные запроса (для middleware и handlers).
type Values map[string]any

// SetValues сохраняет значения в контексте.
func SetValues(ctx context.Context, m Values) context.Context {
	return context.WithValue(ctx, keyValues, m)
}

// GetValue возвращает значение по ключу из контекста.
func GetValue(ctx context.Context, key string) (any, bool) {
	v, ok := ctx.Value(keyValues).(Values)
	if !ok {
		return nil, false
	}
	val, ok := v[key]
	return val, ok
}
