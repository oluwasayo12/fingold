package repositories

import (
	"github.com/goravel/fingold/app/models"
	"github.com/goravel/framework/facades"
)

type LedgerAccountRepository struct {
}

func NewLedgerAccountRepository() *LedgerAccountRepository {
	return &LedgerAccountRepository{}
}

func (r *LedgerAccountRepository) FindByWalletID(walletID uint) (*models.LedgerAccount, error) {
	var account models.LedgerAccount
	err := facades.Orm().Query().Where("wallet_id", walletID).First(&account)
	if err != nil {
		return nil, err
	}
	return &account, nil
}
