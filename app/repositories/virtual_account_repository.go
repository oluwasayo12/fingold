package repositories

import (
	"github.com/goravel/fingold/app/models"
	"github.com/goravel/framework/facades"
)

type VirtualAccountRepository struct {
}

func NewVirtualAccountRepository() *VirtualAccountRepository {
	return &VirtualAccountRepository{}
}

func (r *VirtualAccountRepository) Create(va *models.VirtualAccount) error {
	return facades.Orm().Query().Create(va)
}

func (r *VirtualAccountRepository) FindByUserID(userID uint) (*models.VirtualAccount, error) {
	var va models.VirtualAccount
	err := facades.Orm().Query().Where("user_id", userID).First(&va)
	if err != nil {
		return nil, err
	}
	return &va, nil
}
