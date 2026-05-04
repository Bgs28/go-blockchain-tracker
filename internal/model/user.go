package model

import "time"

type User struct {
	ID        int `json:"id"`
	UserName  string `json:"username"`
	Password  string `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}