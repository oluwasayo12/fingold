package providers

import (
	"github.com/goravel/fingold/database/migrations"
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/facades"
)

type DatabaseServiceProvider struct {
}

func (provider *DatabaseServiceProvider) Register(app foundation.Application) {
}

func (provider *DatabaseServiceProvider) Boot(app foundation.Application) {
	facades.Schema().Register([]schema.Migration{
		&migrations.CreateUsersTable{},
		&migrations.CreateWalletsTable{},
		&migrations.CreateLedgerAccountsTable{},
		&migrations.CreateTransactionsTable{},
		&migrations.CreateLedgerEntriesTable{},
		&migrations.CreateVirtualAccountsTable{},
		&migrations.AddBalanceToWalletsTable{},
	})
}
