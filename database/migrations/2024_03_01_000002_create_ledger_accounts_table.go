package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"
)

type CreateLedgerAccountsTable struct {
}

func (r *CreateLedgerAccountsTable) Signature() string {
	return "2024_03_01_000002_create_ledger_accounts_table"
}

func (r *CreateLedgerAccountsTable) Up() error {
	return facades.Schema().Create("ledger_accounts", func(table schema.Blueprint) {
		table.ID()
		table.UnsignedBigInteger("wallet_id")
		table.String("type") // ASSET, LIABILITY
		table.Timestamps()

		table.Foreign("wallet_id").References("id").On("wallets").CascadeOnDelete()
	})
}

func (r *CreateLedgerAccountsTable) Down() error {
	return facades.Schema().DropIfExists("ledger_accounts")
}
