package repositories

import (
	"fmt"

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
	var vas []models.VirtualAccount
	err := facades.Orm().Query().Where("user_id = ?", userID).Get(&vas)
	if err != nil {
		return nil, err
	}
	if len(vas) == 0 {
		return nil, fmt.Errorf("record not found")
	}
	return &vas[0], nil
}
