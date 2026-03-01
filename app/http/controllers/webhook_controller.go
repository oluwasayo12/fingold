package controllers

import (
	"github.com/goravel/fingold/app/models"
	"github.com/goravel/fingold/app/repositories"
	"github.com/goravel/fingold/app/services"
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
)

type WebhookController struct {
	ledgerService   *services.LedgerService
	userRepo        *repositories.UserRepository
}

func NewWebhookController() *WebhookController {
	return &WebhookController{
		ledgerService:   services.NewLedgerService(),
		userRepo:        repositories.NewUserRepository(),
	}
}

func (c *WebhookController) HandleCray(ctx http.Context) http.Response {
	var payload map[string]interface{}
	if err := ctx.Request().Bind(&payload); err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]string{"error": "Invalid payload"})
	}
	
	eventType, ok := payload["event"].(string)
	if !ok {
		return ctx.Response().Json(http.StatusBadRequest, map[string]string{"error": "Event type missing"})
	}
	
	if eventType == "deposit.success" {
		data := payload["data"].(map[string]interface{})
		reference := data["reference"].(string)
		amount := data["amount"].(float64)
		currency := data["currency"].(string)
		email := data["customer_email"].(string) 
		
		user, err := c.userRepo.FindByEmail(email)
		if err != nil {
			return ctx.Response().Json(http.StatusNotFound, map[string]string{"error": "User not found"})
		}
		
		_, err = c.ledgerService.CreateTransaction(
			user.ID,
			models.TransactionTypeDeposit,
			currency,
			amount,
			reference,
			reference,
			models.TransactionStatusSuccess,
		)
		if err != nil {
			return ctx.Response().Json(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
	} else if eventType == "payout.success" {
		data := payload["data"].(map[string]interface{})
		reference := data["reference"].(string)
		
		transRepo := repositories.NewTransactionRepository()
		tx, err := transRepo.FindByReference(reference)
		if err != nil {
			return ctx.Response().Json(http.StatusNotFound, map[string]string{"error": "Transaction not found"})
		}
		
		if tx.Status == models.TransactionStatusPending {
			tx.Status = models.TransactionStatusSuccess
			facades.Orm().Query().Save(tx)
		}
	} else if eventType == "payout.failed" {
		data := payload["data"].(map[string]interface{})
		reference := data["reference"].(string)
		amount := data["amount"].(float64)
		
		transRepo := repositories.NewTransactionRepository()
		tx, err := transRepo.FindByReference(reference)
		if err != nil {
			return ctx.Response().Json(http.StatusNotFound, map[string]string{"error": "Transaction not found"})
		}
		
		if tx.Status == models.TransactionStatusPending || tx.Status == models.TransactionStatusSuccess {
			tx.Status = models.TransactionStatusFailed
			facades.Orm().Query().Save(tx)
			
			// Refund
			refundRef := "REFUND_" + reference
			_, _ = c.ledgerService.CreateTransaction(
				tx.UserID,
				models.TransactionTypeDeposit,
				tx.Currency,
				amount,
				refundRef,
				refundRef,
				models.TransactionStatusSuccess,
			)
		}
	}
	
	return ctx.Response().Success().Json(map[string]string{"status": "ok"})
}
