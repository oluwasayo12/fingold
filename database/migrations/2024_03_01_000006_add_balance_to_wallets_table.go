package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"
)

type AddBalanceToWalletsTable struct {
}

func (r *AddBalanceToWalletsTable) Signature() string {
	return "2024_03_01_000006_add_balance_to_wallets_table"
}

func (r *AddBalanceToWalletsTable) Up() error {
	return facades.Schema().Table("wallets", func(table schema.Blueprint) {
		table.Decimal("balance").Total(20).Places(4).Default(0)
	})
}

func (r *AddBalanceToWalletsTable) Down() error {
	return facades.Schema().Table("wallets", func(table schema.Blueprint) {
		table.DropColumn("balance")
	})
}
