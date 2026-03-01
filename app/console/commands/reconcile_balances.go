package commands

import (
	"github.com/goravel/fingold/app/jobs"
	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"
	"github.com/goravel/framework/contracts/queue"
	"github.com/goravel/framework/facades"
)

type ReconcileBalances struct {
}

func (receiver *ReconcileBalances) Signature() string {
	return "reconcile:balances"
}

func (receiver *ReconcileBalances) Description() string {
	return "Reconcile wallet balances with ledger entries"
}

func (receiver *ReconcileBalances) Extend() command.Extend {
	return command.Extend{}
}

func (receiver *ReconcileBalances) Handle(ctx console.Context) error {
	facades.Log().Info("Starting Reconciliation Job...")
	
	// Dispatch Job
	if err := facades.Queue().Job(&jobs.ReconcileBalancesJob{}, []queue.Arg{}).Dispatch(); err != nil {
		facades.Log().Error("Failed to dispatch reconciliation job: " + err.Error())
		return err
	}
	
	facades.Log().Info("Reconciliation Job Dispatched.")
	return nil
}
