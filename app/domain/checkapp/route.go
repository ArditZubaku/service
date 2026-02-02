package checkapp

import "github.com/ArditZubaku/service/foundation/web"

// Routes adds specific routes for this group.
func Routes(app *web.App) {
	app.HandleFuncNoMiddleware("GET /liveness", liveness)
	app.HandleFuncNoMiddleware("GET /readiness", readiness)
	app.HandleFunc("GET /testerr", testerr)
	app.HandleFunc("GET /testpanic", testpanic)
}
