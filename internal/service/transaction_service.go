package service

import (
	"go-blockchain-tracker/internal/model"
	"go-blockchain-tracker/internal/repository"
)

type TransactionService struct {
	Repo *repository.TransactionRepository
}

func NewTransactionService (repo *repository.TransactionRepository) *TransactionService {
	return &TransactionService{Repo: repo}
}

// GetByWalletID get all transactions from particular wallet
func (s *TransactionService) GetByWalletID(walletID int) ([]model.Transaction, error) {
	return s.Repo.GetAllByWalletID(walletID)
}