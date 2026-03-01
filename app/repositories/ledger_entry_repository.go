package repositories

import (
	"github.com/goravel/fingold/app/models"
	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"
)

type LedgerEntryRepository struct {
}

func NewLedgerEntryRepository() *LedgerEntryRepository {
	return &LedgerEntryRepository{}
}

func (r *LedgerEntryRepository) Create(tx orm.Query, entry *models.LedgerEntry) error {
	if tx == nil {
		tx = facades.Orm().Query()
	}
	return tx.Create(entry)
}

func (r *LedgerEntryRepository) GetCreditsAndDebits(tx orm.Query, accountID uint) (float64, float64, error) {
	if tx == nil {
		tx = facades.Orm().Query()
	}

	var credits float64
	var debits float64

	// Using standard Gorm approach via Goravel facade
	// Note: Scan destination should be pointer to float64
	err := tx.Table("ledger_entries").
		Where("ledger_account_id = ?", accountID).
		Where("direction = ?", models.LedgerDirectionCredit).
		Select("COALESCE(SUM(amount), 0)").Scan(&credits)
	if err != nil {
		return 0, 0, err
	}

	err = tx.Table("ledger_entries").
		Where("ledger_account_id = ?", accountID).
		Where("direction = ?", models.LedgerDirectionDebit).
		Select("COALESCE(SUM(amount), 0)").Scan(&debits)
	if err != nil {
		return 0, 0, err
	}

	return credits, debits, nil
}
