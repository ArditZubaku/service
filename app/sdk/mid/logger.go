package mid

import (
	"context"
	"fmt"

	"github.com/ArditZubaku/service/foundation/logger"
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
	// v := web.GetValues(ctx)

	if rawQuery != "" {
		path = fmt.Sprintf("%s?%s", path, rawQuery)
	}

	log.Info(
		ctx,
		"request started",
		"method", method,
		"path", path,
		"remoteaddr", remoteAddr,
	)

	err := handler(ctx)

	log.Info(
		ctx,
		"request completed",
		"method", method,
		"path", path,
		"remoteaddr", remoteAddr,
		// "statuscode", v.StatusCode,
		// "since", time.Since(v.Now).String(),
	)

	return err
}
