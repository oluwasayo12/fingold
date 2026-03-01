package jobs

import (
	"github.com/goravel/fingold/app/models"
	"github.com/goravel/fingold/app/repositories"
	"github.com/goravel/fingold/app/services"
)

type CreateVirtualAccountJob struct {
}

// Signature The name and signature of the job.
func (receiver *CreateVirtualAccountJob) Signature() string {
	return "create_virtual_account_job"
}

// Handle Execute the job.
func (receiver *CreateVirtualAccountJob) Handle(args ...any) error {
	userID := args[0].(uint)

	userRepo := repositories.NewUserRepository()
	user, err := userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	crayService := services.NewCrayService()
	res, err := crayService.CreateVirtualAccount(user)
	if err != nil {
		return err
	}

	vaRepo := repositories.NewVirtualAccountRepository()
	va := &models.VirtualAccount{
		UserID:           user.ID,
		AccountNumber:    res["account_number"].(string),
		BankName:         res["bank_name"].(string),
		AccountReference: res["account_reference"].(string),
		Currency:         "NGN",
	}

	return vaRepo.Create(va)
}
