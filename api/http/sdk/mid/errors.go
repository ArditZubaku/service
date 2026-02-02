package mid

import (
	"context"
	"errors"
	"net/http"

	"github.com/ArditZubaku/service/app/sdk/errs"
	"github.com/ArditZubaku/service/app/sdk/mid"
	"github.com/ArditZubaku/service/foundation/logger"
	"github.com/ArditZubaku/service/foundation/web"
)

var codeStatus [17]int

// init maps out the error (our) codes to http status codes.
func init() {
	codeStatus[errs.OK.Value()] = http.StatusOK
	codeStatus[errs.Canceled.Value()] = http.StatusGatewayTimeout
	codeStatus[errs.Unknown.Value()] = http.StatusInternalServerError
	codeStatus[errs.InvalidArgument.Value()] = http.StatusBadRequest
	codeStatus[errs.DeadlineExceeded.Value()] = http.StatusGatewayTimeout
	codeStatus[errs.NotFound.Value()] = http.StatusNotFound
	codeStatus[errs.AlreadyExists.Value()] = http.StatusConflict
	codeStatus[errs.PermissionDenied.Value()] = http.StatusForbidden
	codeStatus[errs.ResourceExhausted.Value()] = http.StatusTooManyRequests
	codeStatus[errs.FailedPrecondition.Value()] = http.StatusBadRequest
	codeStatus[errs.Aborted.Value()] = http.StatusConflict
	codeStatus[errs.OutOfRange.Value()] = http.StatusBadRequest
	codeStatus[errs.Unimplemented.Value()] = http.StatusNotImplemented
	codeStatus[errs.Internal.Value()] = http.StatusInternalServerError
	codeStatus[errs.Unavailable.Value()] = http.StatusServiceUnavailable
	codeStatus[errs.DataLoss.Value()] = http.StatusInternalServerError
	codeStatus[errs.Unauthenticated.Value()] = http.StatusUnauthorized
}

// Errors executes the errors middleware functionality.
func Errors(log *logger.Logger) web.MidHandler {
	return func(next web.Handler) web.Handler {
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
			err := mid.Errors(
				ctx,
				log,
				func(ctx context.Context) error {
					return next(ctx, w, r)
				},
			)

			if err == nil {
				return nil
			}

			var ourErr errs.Error
			if errors.As(err, &ourErr) {
				if writeErr := web.Respond(
					ctx,
					w,
					ourErr,
					codeStatus[ourErr.Code.Value()],
				); writeErr != nil {
					return writeErr
				}
			}

			// Propagate shutdown signal to the base handler
			if web.IsShutdown(err) {
				return err
			}

			return nil
		}
	}
}
