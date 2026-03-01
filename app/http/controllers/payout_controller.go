package controllers

import (
	"time"

	"github.com/goravel/fingold/app/models"
	"github.com/goravel/fingold/app/repositories"
	"github.com/goravel/fingold/app/services"
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
)

type PayoutController struct {
	ledgerService *services.LedgerService
	crayService   *services.CrayService
	transRepo     *repositories.TransactionRepository
}

func NewPayoutController() *PayoutController {
	return &PayoutController{
		ledgerService: services.NewLedgerService(),
		crayService:   services.NewCrayService(),
		transRepo:     repositories.NewTransactionRepository(),
	}
}

func (c *PayoutController) Initiate(ctx http.Context) http.Response {
	var request struct {
		Amount        float64 `json:"amount"`
		BankCode      string  `json:"bank_code"`
		AccountNumber string  `json:"account_number"`
	}
	if err := ctx.Request().Bind(&request); err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]string{"error": "Invalid payload"})
	}

	var user models.User
	if err := facades.Auth(ctx).User(&user); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}
	userID := user.ID

	// 1. Create PENDING Transaction & Debit Ledger (Lock Funds)
	// We use random string for reference
	ref := "PAY_" + request.AccountNumber // Simple ref for demo, ideally UUID

	// Idempotency Key from header?
	idempotencyKey := ctx.Request().Header("Idempotency-Key", ref)

	tx, err := c.ledgerService.CreateTransaction(
		userID,
		models.TransactionTypeWithdrawal,
		"NGN",
		request.Amount,
		ref,
		idempotencyKey,
		models.TransactionStatusPending,
	)
	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	// 2. Call Cray API
	res, err := c.crayService.InitiatePayout(request.AccountNumber, request.BankCode, request.Amount)
	if err != nil {
		// Reverse Transaction (Refund)
		tx.Status = models.TransactionStatusFailed
		facades.Orm().Query().Save(tx)

		// Compensating Transaction
		refundRef := "REFUND_" + ref
		_, _ = c.ledgerService.CreateTransaction(
			userID,
			models.TransactionTypeDeposit, // Refund is a deposit back to wallet
			"NGN",
			request.Amount,
			refundRef,
			refundRef,
			models.TransactionStatusSuccess,
		)

		return ctx.Response().Json(http.StatusBadGateway, map[string]string{"error": "Payout failed"})
	}

	// 3. Update Transaction Status based on Cray Response
	status := res["status"].(string)
	if status == "SUCCESS" {
		tx.Status = models.TransactionStatusSuccess
		facades.Orm().Query().Save(tx)
	} else if status == "FAILED" {
		// FAILED
		tx.Status = models.TransactionStatusFailed
		facades.Orm().Query().Save(tx)
		// Refund
		refundRef := "REFUND_" + ref
		_, _ = c.ledgerService.CreateTransaction(
			userID,
			models.TransactionTypeDeposit,
			"NGN",
			request.Amount,
			refundRef,
			refundRef,
			models.TransactionStatusSuccess,
		)
	}
	// If PENDING, do nothing (wait for webhook)

	return ctx.Response().Json(http.StatusOK, map[string]interface{}{
		"message":   "Payout initiated",
		"reference": ref,
		"status":    status,
	})
}

func (c *PayoutController) GetBanks(ctx http.Context) http.Response {
	banks, err := facades.Cache().Remember("banks_list", 24*time.Hour, func() (any, error) {
		return c.crayService.GetBanks()
	})

	if err != nil {
		return ctx.Response().Json(http.StatusBadGateway, map[string]string{"error": "Failed to fetch banks"})
	}

	return ctx.Response().Json(http.StatusOK, banks)
}
