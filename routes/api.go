package routes

import (
	"github.com/goravel/fingold/app/http/controllers"
	"github.com/goravel/fingold/app/http/middleware"
	"github.com/goravel/framework/contracts/route"
	"github.com/goravel/framework/facades"
)

func Api() {
	authController := controllers.NewAuthController()
	dashboardController := controllers.NewDashboardController()
	payoutController := controllers.NewPayoutController()
	webhookController := controllers.NewWebhookController()
	transactionController := controllers.NewTransactionController()

	facades.Route().Prefix("api/v1").Group(func(router route.Router) {
		// Auth Routes
		router.Post("auth/register", authController.Register)
		router.Post("auth/login", authController.Login)
		
		// Authenticated Routes
		router.Middleware(middleware.Auth()).Group(func(router route.Router) {
			router.Post("auth/verify", authController.Verify)
			
			router.Get("dashboard", dashboardController.Index)
			router.Get("payout/banks", payoutController.GetBanks)
			router.Post("payout", payoutController.Initiate)
			router.Get("transactions", transactionController.Index)
		})
		
		// Webhooks
		router.Post("webhooks/cray", webhookController.HandleCray)
	})
}
