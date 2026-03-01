package services

import (
	"errors"
	"fmt"

	"github.com/goravel/fingold/app/models"
	"github.com/goravel/fingold/app/repositories"
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
)

type AuthService struct {
	userRepo   *repositories.UserRepository
	walletRepo *repositories.WalletRepository
	enc        *EncryptionService
}

func NewAuthService() *AuthService {
	return &AuthService{
		userRepo:   repositories.NewUserRepository(),
		walletRepo: repositories.NewWalletRepository(),
		enc:        NewEncryptionService(),
	}
}

func (s *AuthService) Register(ctx http.Context, fullName, email, password, bvn, nin string) (*models.User, string, error) {
	fmt.Printf("DEBUG: Registering user with email: %s\n", email)
	// Check if user exists
	existingUser, err := s.userRepo.FindByEmail(email)
	if err == nil {
		fmt.Printf("DEBUG: Found existing user: ID=%d, Email=%s\n", existingUser.ID, existingUser.Email)
		return nil, "", errors.New("user already exists")
	} else {
		fmt.Printf("DEBUG: User not found (err: %v)\n", err)
	}

	// Hash password
	hashedPassword, err := facades.Hash().Make(password)
	if err != nil {
		return nil, "", err
	}

	// Encrypt BVN/NIN
	encBVN, err := s.enc.Encrypt(bvn)
	if err != nil {
		return nil, "", err
	}
	encNIN, err := s.enc.Encrypt(nin)
	if err != nil {
		return nil, "", err
	}

	// Create User
	user := &models.User{
		FullName: fullName,
		Email:    email,
		Password: hashedPassword,
		BVN:      encBVN,
		NIN:      encNIN,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, "", err
	}

	// Create Wallets
	currencies := []string{"NGN", "USD", "GHS"}
	for _, c := range currencies {
		wallet := &models.Wallet{
			UserID:   user.ID,
			Currency: c,
		}
		if err := s.walletRepo.Create(wallet); err != nil {
			return nil, "", err
		}

		// Create Ledger Account (Liability)
		ledgerAccount := &models.LedgerAccount{
			WalletID: wallet.ID,
			Type:     models.LedgerAccountTypeLiability,
		}
		if err := facades.Orm().Query().Create(ledgerAccount); err != nil {
			return nil, "", err
		}
	}

	// Generate Token
	token, err := facades.Auth(ctx).Login(user)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (s *AuthService) VerifyEmail(email, otp string) (*models.User, error) {
	// Simple OTP check (mocked: 12345678)
	if otp != "12345678" {
		return nil, errors.New("invalid OTP")
	}

	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}

	if user.EmailVerified {
		return user, nil
	}

	user.EmailVerified = true
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(ctx http.Context, email, password string) (*models.User, string, error) {
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, "", errors.New("invalid credentials")
	}

	if !facades.Hash().Check(password, user.Password) {
		return nil, "", errors.New("invalid credentials")
	}

	token, err := facades.Auth(ctx).Login(user)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}
