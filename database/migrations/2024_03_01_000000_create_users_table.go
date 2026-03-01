package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"
)

type CreateUsersTable struct {
}

func (r *CreateUsersTable) Signature() string {
	return "2024_03_01_000000_create_users_table"
}

func (r *CreateUsersTable) Up() {
	facades.Schema().Create("users", func(table schema.Blueprint) {
		table.ID()
		table.String("full_name")
		table.String("email").Unique()
		table.String("password")
		table.Text("bvn") // Encrypted
		table.Text("nin") // Encrypted
		table.Boolean("email_verified").Default(false)
		table.Timestamps()
	})
}

func (r *CreateUsersTable) Down() {
	facades.Schema().DropIfExists("users")
}
