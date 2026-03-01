package models

import (
	"github.com/goravel/framework/database/orm"
)

type LedgerAccountType string

const (
	LedgerAccountTypeAsset     LedgerAccountType = "ASSET"
	LedgerAccountTypeLiability LedgerAccountType = "LIABILITY"
)

type LedgerAccount struct {
	orm.Model
	WalletID      uint              `gorm:"column:wallet_id" json:"wallet_id"`
	Wallet        *Wallet           `gorm:"foreignKey:WalletID" json:"wallet"`
	Type          LedgerAccountType `gorm:"column:type" json:"type"`
	LedgerEntries []LedgerEntry     `gorm:"foreignKey:LedgerAccountID" json:"ledger_entries"`
}
