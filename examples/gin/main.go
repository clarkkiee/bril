package main

import (
	"errors"
	"net/http"

	ginadapter "github.com/clarkkiee/bril/adapters/gin"
	"github.com/clarkkiee/bril/bril"
	"github.com/gin-gonic/gin"
)

func main() {
	bril.Init(bril.Config{Debug: true})

	r := gin.New()
	r.Use(ginadapter.RecoveryMiddleware())
	r.Use(ginadapter.ErrorMiddleware())

	r.GET("/panic", func(c *gin.Context) {
		panic(errors.New("something bad happened"))
	})

	r.GET("/error", func(c *gin.Context) {
		c.Error(
			bril.Wrap(
				errors.New("database timeout"),
				bril.CodeInternal,
				bril.SeverityError,
				bril.WithStatus(http.StatusInternalServerError),
				bril.WithContext("operation", "fetch_user"),
			),
		)
	})

	err := r.Run(":8080")
	if err != nil {
		return
	}
}
