package models

import (
	"github.com/goravel/framework/database/orm"
)

type TransactionType string
type TransactionStatus string

const (
	TransactionTypeDeposit    TransactionType = "DEPOSIT"
	TransactionTypeWithdrawal TransactionType = "WITHDRAWAL"
	TransactionTypeTransfer   TransactionType = "TRANSFER"

	TransactionStatusPending TransactionStatus = "PENDING"
	TransactionStatusSuccess TransactionStatus = "SUCCESS"
	TransactionStatusFailed  TransactionStatus = "FAILED"
)

type Transaction struct {
	orm.Model
	UserID         uint              `gorm:"column:user_id" json:"user_id"`
	User           *User             `gorm:"foreignKey:UserID" json:"user"`
	Type           TransactionType   `gorm:"column:type" json:"type"`
	Currency       string            `gorm:"column:currency" json:"currency"`
	Amount         float64           `gorm:"column:amount;type:decimal(20,4)" json:"amount"`
	Reference      string            `gorm:"column:reference" json:"reference"`
	Status         TransactionStatus `gorm:"column:status" json:"status"`
	IdempotencyKey string            `gorm:"column:idempotency_key" json:"idempotency_key"`
	LedgerEntries  []LedgerEntry     `gorm:"foreignKey:TransactionID" json:"ledger_entries"`
}
