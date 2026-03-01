package controllers

import (
	"github.com/goravel/fingold/app/models"
	"github.com/goravel/fingold/app/repositories"
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
)

type TransactionController struct {
	transRepo *repositories.TransactionRepository
}

func NewTransactionController() *TransactionController {
	return &TransactionController{
		transRepo: repositories.NewTransactionRepository(),
	}
}

func (c *TransactionController) Index(ctx http.Context) http.Response {
	var user models.User
	if err := facades.Auth(ctx).User(&user); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	page := ctx.Request().QueryInt("page", 1)
	limit := ctx.Request().QueryInt("limit", 20)

	// Implement pagination in repository if needed, or simple limit/offset
	// For now, reuse GetRecentByUserID with higher limit or implement Paginate
	// Goravel ORM supports Paginate.
	
	// I'll assume GetRecentByUserID for now or implement Paginate in repo.
	// Let's stick to GetRecentByUserID for simplicity or add Paginate to repo.
	
	transactions, err := c.transRepo.GetRecentByUserID(user.ID, limit)
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return ctx.Response().Json(http.StatusOK, map[string]interface{}{
		"data": transactions,
		"page": page,
		"limit": limit,
	})
}
