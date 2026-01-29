package mid

import (
	"context"

	"github.com/ArditZubaku/service/app/sdk/errs"
	"github.com/ArditZubaku/service/foundation/logger"
)

// Errors handles errors coming out of the call chain. Logs them.
// It detects normal application errors which are used to respond to the client in a uniform way.
func Errors(ctx context.Context, log *logger.Logger, handler Handler) error {
	err := handler(ctx)
	if err == nil {
		return nil
	}

	log.Error(
		ctx,
		"message",
		"ERROR", err.Error(),
	)

	if errs.IsError(err) {
		return errs.GetError(err)
	}

	return errs.Newf(errs.Unknown, "%s", errs.Unknown.String())
}
