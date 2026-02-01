package checkapp

import "github.com/ArditZubaku/service/foundation/web"

// Routes adds specific routes for this group.
func Routes(app *web.App) {
	app.HandleFunc("GET /liveness", liveness)
	app.HandleFunc("GET /readiness", readiness)
	app.HandleFunc("GET /testerr", testerr)
	app.HandleFunc("GET /testpanic", testpanic)
}
