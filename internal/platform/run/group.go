package run

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Func is a component that runs until ctx is cancelled, then returns.
type Func func(ctx context.Context) error

type component struct {
	name string
	fn   Func
}

type Group struct {
	components []component
}

// Add registers a component under a name (used to label its error).
func (g *Group) Add(name string, fn Func) {
	g.components = append(g.components, component{name: name, fn: fn})
}

func (g *Group) Run(ctx context.Context) error {
	if len(g.components) == 0 {
		return nil
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errs := make(chan error, len(g.components))
	var wg sync.WaitGroup
	for _, c := range g.components {
		wg.Add(1)
		go func(c component) {
			defer wg.Done()
			err := c.fn(ctx)
			cancel() // first component to finish brings the rest down
			if err != nil && !errors.Is(err, context.Canceled) {
				errs <- fmt.Errorf("%s: %w", c.name, err)
			}
		}(c)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		return err
	}
	return nil
}
