// Package mux provides support to bind domain level routes
// to the application mux.
package mux

import (
	"os"

	"github.com/ArditZubaku/service/app/domain/checkapp"
	"github.com/ArditZubaku/service/foundation/web"
)

// WebAPI constructs a http.Handler with all application routes bound.
func WebAPI(shutdown chan os.Signal, mw ...web.MidHandler) *web.App {
	mux := web.NewApp(shutdown, mw...)

	checkapp.Routes(mux)

	return mux
}
