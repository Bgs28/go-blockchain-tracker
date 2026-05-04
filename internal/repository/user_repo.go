package repository

import (
	"database/sql"
	"go-blockchain-tracker/internal/model"
)

type UserRepository struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

// Create new User to Database
func (r *UserRepository) Create(user model.User) error {
	_, err := r.DB.Exec(
		"INSERT INTO users(username, password) values(?,?)",
		&user.UserName,
		&user.Password,
	)

	return err
}

// GetByUsername to find user by Username (for Login)
func (r *UserRepository) GetByUsername(username string) (*model.User, error) {
 var user model.User
 err := r.DB.QueryRow(
	"SELECT id, username, password, created_at FROM users WHERE username = ?",
	username,
 ).Scan(
	&user.ID,
	&user.UserName,
	&user.Password,
	&user.CreatedAt,
 )

 if err == sql.ErrNoRows{
	return nil, nil //user not found not error
 }

 if err != nil {
	return nil, err
 }

 return &user, err
}