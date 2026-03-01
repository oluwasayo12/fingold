package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"
)

type CreateTransactionsTable struct {
}

func (r *CreateTransactionsTable) Signature() string {
	return "2024_03_01_000003_create_transactions_table"
}

func (r *CreateTransactionsTable) Up() error {
	return facades.Schema().Create("transactions", func(table schema.Blueprint) {
		table.ID()
		table.UnsignedBigInteger("user_id")
		table.String("type") // DEPOSIT, WITHDRAWAL, TRANSFER
		table.String("currency", 3)
		table.Decimal("amount").Total(20).Places(4)
		table.String("reference")
		table.String("status") // PENDING, SUCCESS, FAILED
		table.String("idempotency_key")
		table.Timestamps()

		table.Foreign("user_id").References("id").On("users").CascadeOnDelete()
		table.Unique("reference")
		table.Unique("idempotency_key")
	})
}

func (r *CreateTransactionsTable) Down() error {
	return facades.Schema().DropIfExists("transactions")
}
