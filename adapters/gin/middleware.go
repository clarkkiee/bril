package ginadapter

import (
	"fmt"
	"net/http"

	"github.com/clarkkiee/bril/bril"
	"github.com/gin-gonic/gin"
)

// RecoveryMiddleware handles panics and converts them to bril errors
func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		var be *bril.Error

		switch v := recovered.(type) {
		case *bril.Error:
			be = v
		case error:
			be = bril.Wrap(
				v,
				bril.CodeInternal,
				bril.SeverityCritical,
				bril.WithStatus(http.StatusInternalServerError),
			)
		default:
			be = bril.Wrap(
				fmt.Errorf("%v", v),
				bril.CodeInternal,
				bril.SeverityCritical,
				bril.WithStatus(http.StatusInternalServerError),
			)
		}

		c.JSON(be.Status(), be.Expose())
		c.Abort()
	})
}

func ErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		lastErr := c.Errors.Last()
		if lastErr == nil || lastErr.Err == nil {
			return
		}

		be, ok := lastErr.Err.(*bril.Error)
		if !ok {
			be = bril.Wrap(
				lastErr.Err,
				bril.CodeInternal,
				bril.SeverityError,
				bril.WithStatus(http.StatusInternalServerError),
			)
		}

		if !c.Writer.Written() {
			c.JSON(be.Status(), be.Expose())
		}
	}
}
