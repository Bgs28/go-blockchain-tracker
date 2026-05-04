package repository

import (
	"database/sql"
	"go-blockchain-tracker/internal/model"
)

type WalletRepository struct {
	DB *sql.DB
}

func NewWalletRepository(db *sql.DB) *WalletRepository {
	return &WalletRepository{DB: db}
}

// GetAllByUserID to get all wallet from particular User
func (r *WalletRepository) GetAllByUserID(UserID int) ([]model.Wallet, error){
	 
	rows, err := r.DB.Query("SELECT id, user_id, address, label, network, created_at FROM wallets WHERE user_id = ?", UserID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var wallets []model.Wallet

	for rows.Next() {
		var w model.Wallet
		err := rows.Scan(
			&w.ID,
			&w.UserID,
			&w.Address,
			&w.Label,
			&w.Network,
			&w.CreatedAt,
		)

		if err != nil {
			return nil, err
		}
		wallets = append(wallets, w)
	}

	return wallets, nil
}

// GetAll to get all wallet(to tracking by worker)
func (r *WalletRepository) GetAll() ([]model.Wallet, error){
	rows, err := r.DB.Query("SELECT id, user_id, address, label, network, created_at FROM wallets")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var wallets []model.Wallet

	for rows.Next() {
		var w model.Wallet
		err := rows.Scan(
			&w.ID,
			&w.UserID,
			&w.Address,
			&w.Label,
			&w.Network,
			&w.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		wallets = append(wallets, w)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return wallets, nil
}

// Create New Wallet to Database
func (r *WalletRepository) Create(wallet model.Wallet) error {
	_, err := r.DB.Exec(
		"INSERT INTO wallets(user_id, address, label, network) VALUES (?,?,?,?)",
		wallet.UserID,
		wallet.Address,
		wallet.Label,
		wallet.Network,
	)
	return err
}

// Delete wallet based on userId and ID
func(r *WalletRepository) Delete(id int, userID int) error {
	_, err := r.DB.Exec(
		"DELETE FROM wallets WHERE id = ? AND user_id = ?",
		id, userID,
	)

	return err
}