package main

import (
	"errors"

	echoadapter "github.com/clarkkiee/bril/adapters/echo"
	"github.com/clarkkiee/bril/bril"
	"github.com/labstack/echo/v5"
)

func main() {
	bril.Init(bril.Config{Debug: true})

	e := echo.New()
	e.HTTPErrorHandler = echoadapter.CustomErrorHandler()

	e.GET("/error", func(c *echo.Context) error {
		return bril.Wrap(
			errors.New("invalid input"),
			bril.CodeValidation,
			bril.SeverityWarning,
			bril.WithStatus(400),
			bril.WithContext("field", "email"),
		)
	})

	if err := e.Start(":8080"); err != nil {
		panic(err)
	}
}
