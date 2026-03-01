package models

import (
	"github.com/goravel/framework/database/orm"
)

type LedgerDirection string

const (
	LedgerDirectionDebit  LedgerDirection = "DEBIT"
	LedgerDirectionCredit LedgerDirection = "CREDIT"
)

type LedgerEntry struct {
	orm.Model
	TransactionID   uint            `gorm:"column:transaction_id" json:"transaction_id"`
	Transaction     *Transaction    `gorm:"foreignKey:TransactionID" json:"transaction"`
	LedgerAccountID uint            `gorm:"column:ledger_account_id" json:"ledger_account_id"`
	LedgerAccount   *LedgerAccount  `gorm:"foreignKey:LedgerAccountID" json:"ledger_account"`
	Amount          float64         `gorm:"column:amount;type:decimal(20,4)" json:"amount"`
	Direction       LedgerDirection `gorm:"column:direction" json:"direction"`
}
