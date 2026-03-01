package repositories

import (
	"fmt"

	"github.com/goravel/fingold/app/models"
	"github.com/goravel/framework/facades"
)

type LedgerAccountRepository struct {
}

func NewLedgerAccountRepository() *LedgerAccountRepository {
	return &LedgerAccountRepository{}
}

func (r *LedgerAccountRepository) FindByWalletID(walletID uint) (*models.LedgerAccount, error) {
	var accounts []models.LedgerAccount
	err := facades.Orm().Query().Where("wallet_id = ?", walletID).Get(&accounts)
	if err != nil {
		return nil, err
	}
	if len(accounts) == 0 {
		return nil, fmt.Errorf("record not found")
	}
	return &accounts[0], nil
}
