package fiberadapter

import (
	"errors"

	"github.com/clarkkiee/bril/bril"
	"github.com/gofiber/fiber/v3"
)

func ErrorHandler() fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		var be *bril.Error
		if fe, ok := err.(*fiber.Error); ok {
			be = bril.Wrap(
				fe,
				bril.CodeInternal,
				bril.SeverityError,
				bril.WithStatus(fe.Code),
			)
		} else if !errors.As(err, &be) {
			be = bril.Wrap(
				err,
				bril.CodeInternal,
				bril.SeverityError,
				bril.WithStatus(fiber.StatusInternalServerError),
			)
		}

		return c.Status(be.Status()).JSON(be.Expose())
	}
}
