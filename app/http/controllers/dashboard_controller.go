package controllers

import (
	"github.com/goravel/fingold/app/models"
	"github.com/goravel/fingold/app/repositories"
	"github.com/goravel/fingold/app/services"
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
)

type DashboardController struct {
	ledgerService   *services.LedgerService
	userRepo        *repositories.UserRepository
	transactionRepo *repositories.TransactionRepository
	walletRepo      *repositories.WalletRepository
	vaRepo          *repositories.VirtualAccountRepository
}

func NewDashboardController() *DashboardController {
	return &DashboardController{
		ledgerService:   services.NewLedgerService(),
		userRepo:        repositories.NewUserRepository(),
		transactionRepo: repositories.NewTransactionRepository(),
		walletRepo:      repositories.NewWalletRepository(),
		vaRepo:          repositories.NewVirtualAccountRepository(),
	}
}

func (c *DashboardController) Index(ctx http.Context) http.Response {
	var user models.User
	if err := facades.Auth(ctx).User(&user); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}
	userID := user.ID
	
	// 1. Get Balances
	balances := make(map[string]float64)
	currencies := []string{"NGN", "USD", "GHS"}
	
	for _, curr := range currencies {
		wallet, err := c.walletRepo.FindByUserIDAndCurrency(userID, curr)
		if err == nil {
			bal, _ := c.ledgerService.GetWalletBalance(wallet.ID)
			balances[curr] = bal
		} else {
			balances[curr] = 0
		}
	}
	
	// 2. Recent Transactions
	transactions, _ := c.transactionRepo.GetRecentByUserID(userID, 5)
	
	// 3. Virtual Account
	va, _ := c.vaRepo.FindByUserID(userID)
	vaData := map[string]string{
		"account_number": "N/A",
		"bank_name": "N/A",
	}
	if va != nil {
		vaData["account_number"] = va.AccountNumber
		vaData["bank_name"] = va.BankName
	}
	
	return ctx.Response().Json(http.StatusOK, map[string]interface{}{
		"user": user,
		"balances": balances,
		"virtual_account": vaData,
		"recent_transactions": transactions,
	})
}
