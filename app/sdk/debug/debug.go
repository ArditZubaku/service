// Package debug provides handler support for the debugging endpoints.
package debug

import (
	"context"
	"expvar"
	"net/http"
	"net/http/pprof"

	"github.com/ArditZubaku/service/foundation/logger"
	"github.com/arl/statsviz"
)

// Mux registers all the debug routes from the standard library into a new mux
// bypassing the use of the DefaultServerMux. Using the DefaultServerMux would
// be a security risk since a dependency could inject a handler into our service
// without us knowing it.
func Mux(ctx context.Context, log *logger.Logger) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	mux.Handle("/debug/vars/", expvar.Handler())

	if err := statsviz.Register(mux); err != nil {
		log.Error(
			ctx,
			"Failed to register the Statsviz HTTP handlers",
			"err", err,
		)
	}

	return mux
}
