package repository

import (
	"database/sql"
	"go-blockchain-tracker/internal/model"
)

type TransactionRepository struct {
	DB *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{DB: db}
}

// GetAllByWalletID get all transaction from particular wallet
func (r *TransactionRepository) GetAllByWalletID(walletID int) ([]model.Transaction, error) {
	rows, err := r.DB.Query(
		`SELECT id, wallet_id, tx_hash, from_addr, to_addr, value, gas_used, status, timestamp, created_at 
		FROM transactions WHERE wallet_id = ? ORDER BY timestamp DESC`,
		walletID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []model.Transaction
	for rows.Next() {
		var t model.Transaction
		err := rows.Scan(
			&t.ID, &t.WalletID, &t.TxHash, &t.FromAddr,
			&t.ToAddr, &t.Value, &t.GasUsed, &t.Status,
			&t.Timestamp, &t.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}
	return transactions, nil
}

// Save new Transaction to database
// use INSERT IGNORE to avoid errors if tx_hash already exist(duplicate transaction)
func (r *TransactionRepository) Save(tx model.Transaction) error {
	_, err := r.DB.Exec(
		`INSERT IGNORE INTO transactions 
		(wallet_id, tx_hash, from_addr, to_addr, value, gas_used, status, timestamp) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		tx.WalletID, tx.TxHash, tx.FromAddr, tx.ToAddr,
		tx.Value, tx.GasUsed, tx.Status, tx.Timestamp,
	)
	return err
}