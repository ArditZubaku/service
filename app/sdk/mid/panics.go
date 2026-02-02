package mid

import (
	"context"
	"fmt"
	"runtime/debug"

	"github.com/ArditZubaku/service/app/sdk/metrics"
)

// Panics recovers from panics and converts the panic to an error so it is
// reported in Metrics and handled in Errors.
func Panics(ctx context.Context, handler Handler) (err error) {
	// Defer a function to recover from a panic and
	// set the err return variable after the fact.
	defer func() {
		if r := recover(); r != nil {
			trace := debug.Stack()
			err = fmt.Errorf("PANIC [%v] TRACE[%s]", r, string(trace))

			metrics.AddPanics(ctx)
		}
	}()

	return handler(ctx)
}
