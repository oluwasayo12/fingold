package services

import (
	"errors"

	"github.com/goravel/fingold/app/models"
	"github.com/goravel/fingold/app/repositories"
	"github.com/goravel/framework/facades"
)

type LedgerService struct {
	walletRepo        *repositories.WalletRepository
	ledgerAccountRepo *repositories.LedgerAccountRepository
	transactionRepo   *repositories.TransactionRepository
	ledgerEntryRepo   *repositories.LedgerEntryRepository
}

func NewLedgerService() *LedgerService {
	return &LedgerService{
		walletRepo:        repositories.NewWalletRepository(),
		ledgerAccountRepo: repositories.NewLedgerAccountRepository(),
		transactionRepo:   repositories.NewTransactionRepository(),
		ledgerEntryRepo:   repositories.NewLedgerEntryRepository(),
	}
}

func (s *LedgerService) GetWalletBalance(walletID uint) (float64, error) {
	wallet, err := s.walletRepo.FindByID(walletID)
	if err != nil {
		return 0, err
	}
	return wallet.Balance, nil
}

func (s *LedgerService) CalculateLedgerBalance(walletID uint) (float64, error) {
	account, err := s.ledgerAccountRepo.FindByWalletID(walletID)
	if err != nil {
		return 0, err
	}

	credits, debits, err := s.ledgerEntryRepo.GetCreditsAndDebits(nil, account.ID)
	if err != nil {
		return 0, err
	}

	if account.Type == models.LedgerAccountTypeLiability {
		// Liability (Wallet): Balance = Credits (Deposits) - Debits (Withdrawals)
		return credits - debits, nil
	} else {
		// Asset: Balance = Debits - Credits
		return debits - credits, nil
	}
}

// CreateTransaction handles deposits, withdrawals
func (s *LedgerService) CreateTransaction(userID uint, txType models.TransactionType, currency string, amount float64, reference, idempotencyKey string, status models.TransactionStatus) (*models.Transaction, error) {
	// Idempotency check
	existing, err := s.transactionRepo.FindByIdempotencyKey(idempotencyKey)
	if err == nil && existing != nil {
		return existing, nil // Return existing transaction
	}

	// Start Transaction
	tx, err := facades.Orm().Query().Begin()
	if err != nil {
		return nil, err
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Find Wallet and Lock for Update
	var wallet models.Wallet
	if err := tx.LockForUpdate().Where("user_id = ?", userID).Where("currency = ?", currency).First(&wallet); err != nil {
		tx.Rollback()
		return nil, errors.New("wallet not found or locked")
	}

	// Find Ledger Account (needed for entry)
	ledgerAccount, err := s.ledgerAccountRepo.FindByWalletID(wallet.ID)
	if err != nil {
		tx.Rollback()
		return nil, errors.New("ledger account not found")
	}

	// Update Balance based on Transaction Type
	if txType == models.TransactionTypeWithdrawal || txType == models.TransactionTypeTransfer {
		if wallet.Balance < amount {
			tx.Rollback()
			return nil, errors.New("insufficient funds")
		}
		wallet.Balance -= amount
	} else if txType == models.TransactionTypeDeposit {
		wallet.Balance += amount
	}

	// Save Wallet Balance
	if err := tx.Save(&wallet); err != nil {
		tx.Rollback()
		return nil, err
	}

	// Create Transaction Record
	transaction := &models.Transaction{
		UserID:         userID,
		Type:           txType,
		Currency:       currency,
		Amount:         amount,
		Reference:      reference,
		Status:         status,
		IdempotencyKey: idempotencyKey,
	}
	if err := s.transactionRepo.Create(tx, transaction); err != nil {
		tx.Rollback()
		return nil, err
	}

	// Create Ledger Entry
	direction := models.LedgerDirectionCredit
	if txType == models.TransactionTypeWithdrawal || txType == models.TransactionTypeTransfer {
		direction = models.LedgerDirectionDebit
	} else if txType == models.TransactionTypeDeposit {
		direction = models.LedgerDirectionCredit
	}

	entry := &models.LedgerEntry{
		TransactionID:   transaction.ID,
		LedgerAccountID: ledgerAccount.ID,
		Amount:          amount,
		Direction:       direction,
	}
	if err := s.ledgerEntryRepo.Create(tx, entry); err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return transaction, nil
}
