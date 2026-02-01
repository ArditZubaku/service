package mid

import (
	"context"
	"net/http"

	"github.com/ArditZubaku/service/app/sdk/mid"
	"github.com/ArditZubaku/service/foundation/web"
)

func Panics() web.MidHandler {
	var m web.MidHandler = func(handler web.Handler) web.Handler {
		var h web.Handler = func(
			ctx context.Context,
			w http.ResponseWriter,
			r *http.Request,
		) error {
			var handler mid.Handler = func(ctx context.Context) error {
				return handler(ctx, w, r)
			}

			return mid.Panics(ctx, handler)
		}

		return h
	}

	return m
}
