package model

import "time"

type Wallet struct {
	ID        int    `json:"id"`
	UserID    int    `json:"user_id"`
	Address   string `json:"address"`
	Label     string `json:"label"`
	Network   string `json:"network"`
	CreatedAt time.Time `json:created_at`
}