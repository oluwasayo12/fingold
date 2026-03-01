package repositories

import (
	"fmt"

	"github.com/goravel/fingold/app/models"
	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"
)

type WalletRepository struct {
}

func NewWalletRepository() *WalletRepository {
	return &WalletRepository{}
}

func (r *WalletRepository) Create(wallet *models.Wallet) error {
	return facades.Orm().Query().Create(wallet)
}

func (r *WalletRepository) FindByUserIDAndCurrency(userID uint, currency string) (*models.Wallet, error) {
	var wallets []models.Wallet
	err := facades.Orm().Query().Where("user_id = ?", userID).Where("currency = ?", currency).Get(&wallets)
	if err != nil {
		return nil, err
	}
	if len(wallets) == 0 {
		return nil, fmt.Errorf("record not found")
	}
	return &wallets[0], nil
}

func (r *WalletRepository) FindByID(id uint) (*models.Wallet, error) {
	var wallets []models.Wallet
	err := facades.Orm().Query().Where("id = ?", id).Get(&wallets)
	if err != nil {
		return nil, err
	}
	if len(wallets) == 0 {
		return nil, fmt.Errorf("record not found")
	}
	return &wallets[0], nil
}

func (r *WalletRepository) Update(tx orm.Query, wallet *models.Wallet) error {
	if tx == nil {
		tx = facades.Orm().Query()
	}
	return tx.Save(wallet)
}

func (r *WalletRepository) GetAll(limit, offset int) ([]models.Wallet, error) {
	var wallets []models.Wallet
	err := facades.Orm().Query().Limit(limit).Offset(offset).Get(&wallets)
	return wallets, err
}
