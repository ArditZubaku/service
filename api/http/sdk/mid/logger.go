// Package mid provides HTTP protocol level middleware support.
package mid

import (
	"context"
	"net/http"

	"github.com/ArditZubaku/service/app/sdk/mid"
	"github.com/ArditZubaku/service/foundation/logger"
	"github.com/ArditZubaku/service/foundation/web"
)

// Logger executes the logger middleware functionality.
func Logger(log *logger.Logger) web.MidHandler {
	return func(next web.Handler) web.Handler {
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
			return mid.Logger(
				ctx,
				log,
				func(ctx context.Context) error {
					return next(ctx, w, r)
				},
				r.URL.Path,
				r.URL.RawQuery,
				r.Method,
				r.RemoteAddr,
			)
		}
	}
}
