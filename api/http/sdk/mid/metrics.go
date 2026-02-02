package mid

import (
	"context"
	"net/http"

	"github.com/ArditZubaku/service/app/sdk/mid"
	"github.com/ArditZubaku/service/foundation/web"
)

func Metrics() web.MidHandler {
	return func(next web.Handler) web.Handler {
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
			return mid.Metrics(
				ctx,
				func(ctx context.Context) error {
					return next(ctx, w, r)
				},
			)
		}
	}
}
