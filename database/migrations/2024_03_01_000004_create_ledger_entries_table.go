package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"
)

type CreateLedgerEntriesTable struct {
}

func (r *CreateLedgerEntriesTable) Signature() string {
	return "2024_03_01_000004_create_ledger_entries_table"
}

func (r *CreateLedgerEntriesTable) Up() error {
	return facades.Schema().Create("ledger_entries", func(table schema.Blueprint) {
		table.ID()
		table.UnsignedBigInteger("transaction_id")
		table.UnsignedBigInteger("ledger_account_id")
		table.Decimal("amount").Total(20).Places(4)
		table.String("direction") // DEBIT, CREDIT
		table.Timestamps()

		table.Foreign("transaction_id").References("id").On("transactions").CascadeOnDelete()
		table.Foreign("ledger_account_id").References("id").On("ledger_accounts").CascadeOnDelete()
	})
}

func (r *CreateLedgerEntriesTable) Down() error {
	return facades.Schema().DropIfExists("ledger_entries")
}
