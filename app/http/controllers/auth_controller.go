package controllers

import (
	"github.com/goravel/fingold/app/http/requests"
	"github.com/goravel/fingold/app/jobs"
	"github.com/goravel/fingold/app/services"
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/contracts/queue"
	"github.com/goravel/framework/facades"
)

type AuthController struct {
	authService *services.AuthService
}

func NewAuthController() *AuthController {
	return &AuthController{
		authService: services.NewAuthService(),
	}
}

func (c *AuthController) Register(ctx http.Context) http.Response {
	var request requests.RegisterRequest
	errors, err := ctx.Request().ValidateRequest(&request)
	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	if errors != nil {
		return ctx.Response().Json(http.StatusBadRequest, errors.All())
	}

	user, token, err := c.authService.Register(
		ctx,
		request.FullName,
		request.Email,
		request.Password,
		request.BVN,
		request.NIN,
	)
	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	return ctx.Response().Json(http.StatusCreated, map[string]interface{}{
		"user":  user,
		"token": token,
	})
}

func (c *AuthController) Login(ctx http.Context) http.Response {
	email := ctx.Request().Input("email")
	password := ctx.Request().Input("password")

	if email == "" || password == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]string{"error": "email and password are required"})
	}

	user, token, err := c.authService.Login(ctx, email, password)
	if err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	return ctx.Response().Success().Json(map[string]interface{}{
		"user":  user,
		"token": token,
	})
}

func (c *AuthController) Verify(ctx http.Context) http.Response {
	email := ctx.Request().Input("email")
	otp := ctx.Request().Input("otp")

	user, err := c.authService.VerifyEmail(email, otp)
	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	// Dispatch Job
	if err := facades.Queue().Job(&jobs.CreateVirtualAccountJob{}, []queue.Arg{
		{Value: user.ID, Type: "uint"},
	}).Dispatch(); err != nil {
		// Log error but don't fail verification if job fails dispatch
		// facades.Log().Error(err)
	}

	return ctx.Response().Json(http.StatusOK, map[string]string{"message": "Email verified"})
}
