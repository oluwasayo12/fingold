package models

import "github.com/goravel/framework/database/orm"

type VirtualAccount struct {
	orm.Model
	UserID           uint   `gorm:"column:user_id" json:"user_id"`
	AccountNumber    string `gorm:"column:account_number" json:"account_number"`
	BankName         string `gorm:"column:bank_name" json:"bank_name"`
	AccountReference string `gorm:"column:account_reference" json:"account_reference"`
	Currency         string `gorm:"column:currency" json:"currency"`
}
