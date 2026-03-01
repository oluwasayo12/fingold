package repositories

import (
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
	var transaction models.Transaction
	err := facades.Orm().Query().Where("reference", ref).First(&transaction)
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

func (r *TransactionRepository) FindByIdempotencyKey(key string) (*models.Transaction, error) {
	var transaction models.Transaction
	err := facades.Orm().Query().Where("idempotency_key", key).First(&transaction)
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

func (r *TransactionRepository) GetRecentByUserID(userID uint, limit int) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := facades.Orm().Query().Where("user_id", userID).Order("created_at desc").Limit(limit).Get(&transactions)
	return transactions, err
}
