package ctxerr

import "context"

type errKey struct{}

func WithSlot(ctx context.Context) context.Context {
	return context.WithValue(ctx, errKey{}, new(error))
}

func SetErr(ctx context.Context, err error) {
	if p, ok := ctx.Value(errKey{}).(*error); ok {
		*p = err
	}
}

func Err(ctx context.Context) error {
	if p, ok := ctx.Value(errKey{}).(*error); ok {
		return *p
	}
	return nil
}
