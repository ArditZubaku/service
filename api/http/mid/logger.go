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
	var m web.MidHandler = func(handler web.Handler) web.Handler {
		var h web.Handler = func(
			ctx context.Context,
			w http.ResponseWriter,
			r *http.Request,
		) error {
			var handler mid.Handler = func(ctx context.Context) error {
				return handler(ctx, w, r)
			}

			return mid.Logger(
				ctx,
				log,
				handler,
				r.URL.Path,
				r.URL.RawQuery,
				r.Method,
				r.RemoteAddr,
			)
		}

		return h
	}

	return m
}
