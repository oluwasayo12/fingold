package models

import (
	"github.com/goravel/framework/database/orm"
)

type Wallet struct {
	orm.Model
	UserID         uint            `gorm:"column:user_id" json:"user_id"`
	User           *User           `gorm:"foreignKey:UserID" json:"user"`
	Currency       string          `gorm:"column:currency" json:"currency"`
	Balance        float64         `gorm:"column:balance;type:decimal(20,4);default:0" json:"balance"`
	LedgerAccounts []LedgerAccount `gorm:"foreignKey:WalletID" json:"ledger_accounts"`
}
