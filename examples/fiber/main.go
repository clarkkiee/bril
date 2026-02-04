package main

import (
	"errors"

	fiberadapter "github.com/clarkkiee/bril/adapters/fiber"
	"github.com/clarkkiee/bril/bril"
	"github.com/gofiber/fiber/v3"
)

func main() {
	bril.Init(bril.Config{Debug: false})

	app := fiber.New(fiber.Config{
		ErrorHandler: fiberadapter.ErrorHandler(),
	})

	app.Get("/error", func(c fiber.Ctx) error {
		return bril.Wrap(
			errors.New("unauthorized"),
			bril.CodeForbidden,
			bril.SeverityError,
			bril.WithStatus(403),
			bril.WithContext("role", "guest"),
		)
	})

	err := app.Listen(":8080")
	if err != nil {
		return
	}
}
