package console

import (
	"github.com/goravel/fingold/app/console/commands"
	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/schedule"
	"github.com/goravel/framework/facades"
)

type Kernel struct {
}

func (kernel *Kernel) Schedule() []schedule.Event {
	return []schedule.Event{
		facades.Schedule().Command("reconcile:balances").DailyAt("00:00"),
	}
}

func (kernel *Kernel) Commands() []console.Command {
	return []console.Command{
		&commands.ReconcileBalances{},
	}
}
