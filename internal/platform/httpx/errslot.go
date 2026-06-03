package httpx

import "context"

type errKey struct{}

func withErrSlot(ctx context.Context) context.Context {
	return context.WithValue(ctx, errKey{}, new(error))
}

func SetErr(ctx context.Context, err error) {
	if p, ok := ctx.Value(errKey{}).(*error); ok {
		*p = err
	}
}

func reqErr(ctx context.Context) error {
	if p, ok := ctx.Value(errKey{}).(*error); ok {
		return *p
	}
	return nil
}
