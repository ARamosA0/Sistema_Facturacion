package audit

import "context"

// RequestMeta carries audit context for the current request.
type RequestMeta struct {
	RequestID string
	Origin    string
}

type metaKey struct{}

func WithRequestMeta(ctx context.Context, m RequestMeta) context.Context {
	return context.WithValue(ctx, metaKey{}, m)
}

// RequestMetaFrom returns the request's audit context; Origin defaults to "internal".
func RequestMetaFrom(ctx context.Context) RequestMeta {
	m, _ := ctx.Value(metaKey{}).(RequestMeta)
	if m.Origin == "" {
		m.Origin = "internal"
	}
	return m
}
