package services

import (
	"github.com/goravel/fingold/app/models"
)

type CrayService struct {
	enc *EncryptionService
}

func NewCrayService() *CrayService {
	return &CrayService{
		enc: NewEncryptionService(),
	}
}

func (s *CrayService) CreateVirtualAccount(user *models.User) (map[string]interface{}, error) {
	// Decrypt BVN/NIN
	bvn, err := s.enc.Decrypt(user.BVN)
	if err != nil {
		return nil, err
	}
	nin, err := s.enc.Decrypt(user.NIN)
	if err != nil {
		return nil, err
	}

	payload := map[string]interface{}{
		"type":     "Individual",
		"currency": "NGN",
		"bvn":      bvn,
		"nin":      nin,
		"email":    user.Email,
		"name":     user.FullName,
	}
	_ = payload // Suppress unused variable warning

	// Call Cray API (Mocked for now as we don't have keys)
	// resp, err := facades.Http().Post("https://api.crayfi.com/v1/virtual-accounts", payload)

	// returning mock response
	return map[string]interface{}{
		"account_number":    "1234567890",
		"bank_name":         "Cray Bank",
		"account_reference": "REF_" + user.Email,
	}, nil
}

func (s *CrayService) InitiatePayout(accountNumber, bankCode string, amount float64) (map[string]interface{}, error) {
	payload := map[string]interface{}{
		"account_number": accountNumber,
		"bank_code":      bankCode,
		"amount":         amount,
		"currency":       "NGN",
	}
	_ = payload

	// Call Cray API
	// resp, err := facades.Http().Post("https://api.crayfi.com/v1/payouts", payload)

	return map[string]interface{}{
		"status":    "PENDING",
		"reference": "PAY_" + accountNumber,
	}, nil
}

func (s *CrayService) GetBanks() ([]map[string]string, error) {
	// Call Cray API
	// resp, err := facades.Http().Get("https://api.crayfi.com/v1/banks")

	// Mock response
	return []map[string]string{
		{"code": "044", "name": "Access Bank"},
		{"code": "058", "name": "Guaranty Trust Bank"},
		{"code": "033", "name": "United Bank for Africa"},
		{"code": "057", "name": "Zenith Bank"},
		{"code": "011", "name": "First Bank of Nigeria"},
	}, nil
}
