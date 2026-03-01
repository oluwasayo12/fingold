package middleware

import (
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
)

func Auth() http.Middleware {
	return func(ctx http.Context) {
		// Ensure user is authenticated
		if !facades.Auth(ctx).Check() {
			ctx.Request().AbortWithStatus(http.StatusUnauthorized)
			return
		}

		ctx.Request().Next()
	}
}
