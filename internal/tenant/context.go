package tenant

import "context"

type contextKey struct{}

// WithID attaches the authenticated workspace UUID to a request context.
func WithID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, contextKey{}, id)
}

// ID returns the workspace UUID, or an empty string for trusted system/operator work.
func ID(ctx context.Context) string { id, _ := ctx.Value(contextKey{}).(string); return id }
