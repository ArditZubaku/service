package mid

import (
	"context"
	"net/http"

	"github.com/ArditZubaku/service/foundation/logger"
	"github.com/ArditZubaku/service/foundation/web"
)

func Logger(log *logger.Logger) web.MidHandler {
	var m web.MidHandler = func(handler web.Handler) web.Handler {
		var h web.Handler = func(
			ctx context.Context,
			w http.ResponseWriter,
			r *http.Request,
		) error {
			log.Info(
				ctx,
				"request started",
				"method", r.Method,
				"path", r.URL.Path,
				"remoteaddr", r.RemoteAddr,
			)

			err := handler(ctx, w, r)

			log.Info(
				ctx,
				"request completed",
				"method", r.Method,
				"path", r.URL.Path,
				"remoteaddr", r.RemoteAddr,
			)

			return err
		}

		return h
	}

	return m
}
