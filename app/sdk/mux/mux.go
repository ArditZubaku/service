// Package mux provides support to bind domain level routes
// to the application mux.
package mux

import (
	"os"

	"github.com/ArditZubaku/service/app/domain/checkapp"
	"github.com/ArditZubaku/service/app/sdk/mid"
	"github.com/ArditZubaku/service/foundation/logger"
	"github.com/ArditZubaku/service/foundation/web"
)

// WebAPI constructs a http.Handler with all application routes bound.
func WebAPI(log *logger.Logger, shutdown chan os.Signal) *web.App {
	mux := web.NewApp(shutdown, mid.Logger(log))

	checkapp.Routes(mux)

	return mux
}
