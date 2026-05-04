package service

import (
	"errors"
	"go-blockchain-tracker/internal/model"
	"go-blockchain-tracker/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	Repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{Repo: repo}
}

// Register Creates a new user
func (s *UserService) Register(username, password string) error {
	// validation, input must not be Empty
	if username == "" || password == "" {
		return	errors.New("Username and Password cannot be empty")
	}

	// check if the username is already exist
	existing, err := s.Repo.GetByUsername(username)
	if err != nil {
		return err
	}

	if existing != nil {
		return errors.New("username is already exist")
	}

	// hash password before saving it to the database
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := model.User{
		UserName: username,
		Password: string(hashedPassword),
	}

	return s.Repo.Create(user)
}

// Login 
func (s *UserService) Login(username, password string) (*model.User, error) {
	// find user by username
	user, err := s.Repo.GetByUsername(username)
	if err != nil {
		return nil, err
	}

	// if user not found
	if user == nil {
		return nil, errors.New("Incorrect Username or Password")
	}

	// compared the entered password with the hash in the database
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, errors.New("Incorrect username or Password")
	}

	return user, nil
}