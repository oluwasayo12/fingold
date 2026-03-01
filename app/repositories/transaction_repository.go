package repositories

import (
	"fmt"

	"github.com/goravel/fingold/app/models"
	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"
)

type TransactionRepository struct {
}

func NewTransactionRepository() *TransactionRepository {
	return &TransactionRepository{}
}

func (r *TransactionRepository) Create(tx orm.Query, transaction *models.Transaction) error {
	if tx == nil {
		tx = facades.Orm().Query()
	}
	return tx.Create(transaction)
}

func (r *TransactionRepository) FindByReference(ref string) (*models.Transaction, error) {
	var transactions []models.Transaction
	err := facades.Orm().Query().Where("reference = ?", ref).Get(&transactions)
	if err != nil {
		return nil, err
	}
	if len(transactions) == 0 {
		return nil, fmt.Errorf("record not found")
	}
	return &transactions[0], nil
}

func (r *TransactionRepository) FindByIdempotencyKey(key string) (*models.Transaction, error) {
	var transactions []models.Transaction
	err := facades.Orm().Query().Where("idempotency_key = ?", key).Get(&transactions)
	if err != nil {
		return nil, err
	}
	if len(transactions) == 0 {
		return nil, fmt.Errorf("record not found")
	}
	return &transactions[0], nil
}

func (r *TransactionRepository) GetRecentByUserID(userID uint, limit int) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := facades.Orm().Query().Where("user_id = ?", userID).Order("created_at desc").Limit(limit).Get(&transactions)
	return transactions, err
}
