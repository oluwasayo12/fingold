package repositories

import (
	"github.com/goravel/fingold/app/models"
	"github.com/goravel/framework/facades"
)

type UserRepository struct {
}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) Create(user *models.User) error {
	return facades.Orm().Query().Create(user)
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := facades.Orm().Query().Where("email", email).First(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	err := facades.Orm().Query().Where("id", id).First(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) Update(user *models.User) error {
	return facades.Orm().Query().Save(user)
}
