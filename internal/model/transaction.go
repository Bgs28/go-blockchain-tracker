package model

import "time"

type Transaction struct {
	ID        int     `json:"id"`
	WalletID  int     `json:"wallet_id"`
	TxHash    string  `json:"tx_hash"`
	FromAddr  string  `json:"from_addr"`
	ToAddr    string  `json:"to_addr"`
	Value     float64 `json:"value"`
	GasUsed   int64   `json:"gas_used"`
	Status    string  `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	CreatedAt time.Time `json:"created-at"`
}