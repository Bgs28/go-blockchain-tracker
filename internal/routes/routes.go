package routes

import (
	"database/sql"
	"go-blockchain-tracker/config"
	"go-blockchain-tracker/internal/handler"
	"go-blockchain-tracker/internal/middleware"
	"go-blockchain-tracker/internal/repository"
	"go-blockchain-tracker/internal/service"
	"net/http"
)

func RegisterRoutes(db *sql.DB, cfg *config.Config) {
	// Repository
	userRepo 		:= repository.NewUserRepository(db)
	walletRepo 		:= repository.NewWalletRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)

	// Service
	userService 		:= service.NewUserService(userRepo)
	walletService 		:= service.NewWalletService(walletRepo)
	transactionService 	:= service.NewTransactionService(transactionRepo)

	// Handler
	authHandler 		:= handler.NewAuthHandler(userService)
	walletHandler 		:= handler.NewWalletHandler(walletService)
	transactionHandler 	:= handler.NewTransactionHandler(transactionService)

	// Auth Routes
	http.HandleFunc("/register", 	authHandler.Register)
	http.HandleFunc("/login", 		authHandler.Login) 

	// Wallet Routes (JWT required)
	http.Handle("/wallets", middleware.JWTAuth(
		cfg.JWTSecret, 
		http.HandlerFunc(walletHandler.HandleWallet),
	))

	// Transaction Routes (JWT required)
	http.Handle("/transactions", middleware.JWTAuth(
		cfg.JWTSecret,
		http.HandlerFunc(transactionHandler.HandleTransaction),
	))
}