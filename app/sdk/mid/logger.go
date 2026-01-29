package mid

import (
	"context"
	"fmt"
	"time"

	"github.com/ArditZubaku/service/foundation/logger"
	"github.com/ArditZubaku/service/foundation/web"
)

// Logger is a protocol agnostic logger that writes information about the request to the logs.
func Logger(
	ctx context.Context,
	log *logger.Logger,
	handler Handler,
	path,
	rawQuery,
	method,
	remoteAddr string,
) error {
	v := web.GetValues(ctx)

	if rawQuery != "" {
		path = fmt.Sprintf("%s?%s", path, rawQuery)
	}

	log.Info(
		ctx,
		"request started",
		"method", method,
		"path", path,
		"remoteAddr", remoteAddr,
	)

	err := handler(ctx)

	log.Info(
		ctx,
		"request completed",
		"method", method,
		"path", path,
		"remoteAddr", remoteAddr,
		"statusCode", v.StatusCode,
		"took", time.Since(v.Timestamp).String(),
	)

	return err
}
