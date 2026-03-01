package jobs

import (
	"fmt"
	"math"

	"github.com/goravel/fingold/app/repositories"
	"github.com/goravel/fingold/app/services"
	"github.com/goravel/framework/facades"
)

type ReconcileBalancesJob struct {
}

// Signature The name and signature of the job.
func (receiver *ReconcileBalancesJob) Signature() string {
	return "reconcile_balances_job"
}

// Handle Execute the job.
func (receiver *ReconcileBalancesJob) Handle(args ...any) error {
	walletRepo := repositories.NewWalletRepository()
	ledgerService := services.NewLedgerService()
	
	limit := 100
	offset := 0
	
	for {
		wallets, err := walletRepo.GetAll(limit, offset)
		if err != nil {
			return err
		}
		
		if len(wallets) == 0 {
			break
		}
		
		for _, wallet := range wallets {
			ledgerBalance, err := ledgerService.CalculateLedgerBalance(wallet.ID)
			if err != nil {
				facades.Log().Error(fmt.Sprintf("Failed to calculate ledger balance for wallet %d: %v", wallet.ID, err))
				continue
			}
			
			// Compare with tolerance for float
			if math.Abs(wallet.Balance-ledgerBalance) > 0.0001 {
				facades.Log().Error(fmt.Sprintf("Balance Mismatch for Wallet ID %d: Stored Balance = %f, Ledger Balance = %f", wallet.ID, wallet.Balance, ledgerBalance))
				// TODO: Send notification to admin/user
			}
		}
		
		offset += limit
	}
	
	return nil
}
