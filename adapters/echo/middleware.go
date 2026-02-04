package echoadapter

import (
	"errors"
	"net/http"

	"github.com/clarkkiee/bril/bril"
	"github.com/labstack/echo/v5"
)

func CustomErrorHandler() echo.HTTPErrorHandler {
	return func(c *echo.Context, err error) {
		var be *bril.Error

		// Echo HTTP error
		if he, ok := err.(*echo.HTTPError); ok {
			be = bril.Wrap(
				he,
				bril.CodeInternal,
				bril.SeverityError,
				bril.WithStatus(he.Code),
			)
		} else if !errors.As(err, &be) {
			be = bril.Wrap(
				err,
				bril.CodeInternal,
				bril.SeverityError,
				bril.WithStatus(http.StatusInternalServerError),
			)
		}

		err = c.JSON(be.Status(), be.Expose())
		if err != nil {
			return
		}
	}
}
