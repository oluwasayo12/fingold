package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"
)

type CreateWalletsTable struct {
}

func (r *CreateWalletsTable) Signature() string {
	return "2024_03_01_000001_create_wallets_table"
}

func (r *CreateWalletsTable) Up() error {
	return facades.Schema().Create("wallets", func(table schema.Blueprint) {
		table.ID()
		table.UnsignedBigInteger("user_id")
		table.String("currency", 3)
		table.Timestamps()

		table.Foreign("user_id").References("id").On("users").CascadeOnDelete()
		table.Unique("user_id", "currency")
	})
}

func (r *CreateWalletsTable) Down() error {
	return facades.Schema().DropIfExists("wallets")
}
