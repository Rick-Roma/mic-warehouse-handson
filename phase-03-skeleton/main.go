// Command warehouse is the Warehouse BC service entry point.
//
// For CP3 it only wires an HTTP server exposing GET /health. The domain layer
// (entities/, events/, interfaces/) carries the business rules and imports no
// web framework and no DB driver — only this main package knows about Echo.
package main

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	e.HideBanner = true

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	e.Logger.Fatal(e.Start(":8081"))
}
