package mid

import (
	"context"
	"net/http"

	"github.com/ArditZubaku/service/app/sdk/mid"
	"github.com/ArditZubaku/service/foundation/web"
)

func Panics() web.MidHandler {
	return func(handler web.Handler) web.Handler {
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
			return mid.Panics(
				ctx,
				func(ctx context.Context) error {
					return handler(ctx, w, r)
				},
			)
		}
	}
}
