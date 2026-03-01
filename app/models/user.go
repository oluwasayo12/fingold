package models

import (
	"github.com/goravel/framework/database/orm"
)

type User struct {
	orm.Model
	FullName      string `gorm:"column:full_name" json:"full_name"`
	Email         string `gorm:"column:email" json:"email"`
	Password      string `gorm:"column:password" json:"-"`
	BVN           string `gorm:"column:bvn" json:"-"`
	NIN           string `gorm:"column:nin" json:"-"`
	EmailVerified bool   `gorm:"column:email_verified" json:"email_verified"`
	Wallets       []Wallet
}

func (u *User) GetID() uint {
	return u.ID
}

func (u *User) GetAuthIdentifier() string {
	return u.Email
}
