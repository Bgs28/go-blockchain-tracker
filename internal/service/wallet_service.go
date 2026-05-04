package service

import (
	"errors"
	"go-blockchain-tracker/internal/model"
	"go-blockchain-tracker/internal/repository"
)

type WalletService struct {
	Repo *repository.WalletRepository
}

func NewWalletService(repo *repository.WalletRepository) *WalletService {
	return &WalletService{Repo: repo}
}

// GetAll to Get all user's wallet 
func (s *WalletService) GetAll(userID int) ([]model.Wallet, error) {
	return s.Repo.GetAllByUserID(userID)
}

// add New Wallet
func (s *WalletService) Add(userID int, address, label, network string) error {
	// input validation
	if address == ""{
		return errors.New("Address cannot be Empty")
	}

	if network == "" {
		return errors.New("network cannot be Empty")
	}

	// supported network validation
	validNetworks := map[string]bool{
		"ETH": true,
		"BSC": true,
	}

	if !validNetworks[network] {
		return errors.New("Network not supported, use ETH or BSC")
	}

	wallet := model.Wallet{
		UserID: userID,
		Address: address,
		Label: label,
		Network: network,
	}

	return s.Repo.Create(wallet)
}

// delete user's wallet
func (s *WalletService) Delete(id int, userID int) error{
	if id == 0 {
		return	errors.New("Invalid ID")
	}
	return s.Repo.Delete(id, userID)
}

