package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"
)

type CreateVirtualAccountsTable struct {
}

func (r *CreateVirtualAccountsTable) Signature() string {
	return "2024_03_01_000005_create_virtual_accounts_table"
}

func (r *CreateVirtualAccountsTable) Up() error {
	return facades.Schema().Create("virtual_accounts", func(table schema.Blueprint) {
		table.ID()
		table.UnsignedBigInteger("user_id")
		table.String("account_number")
		table.String("bank_name")
		table.String("account_reference")
		table.String("currency", 3)
		table.Timestamps()

		table.Foreign("user_id").References("id").On("users").CascadeOnDelete()
	})
}

func (r *CreateVirtualAccountsTable) Down() error {
	return facades.Schema().DropIfExists("virtual_accounts")
}
