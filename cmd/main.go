package main

import (
	"go-blockchain-tracker/config"
	"go-blockchain-tracker/internal/repository"
	"go-blockchain-tracker/internal/routes"
	"go-blockchain-tracker/internal/service"
	"go-blockchain-tracker/internal/worker"
	"log"
	"net/http"
	"strconv"
)

func main() {
	// configuration from .env
	cfg := config.LoadConfig()

	// connect to Database
	db := config.InitDB(cfg)
	defer db.Close()

	// register all routes
	routes.RegisterRoutes(db, cfg)

	// setup tracker (concurrency)
	walletRepo		:= repository.NewWalletRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)

	trackerService := service.NewTrackerService(
		walletRepo, 
		transactionRepo,
		cfg.EtherscanAPIKey,
		cfg.EtherscanBaseURL,
	)

	// create worker pool with 5 worker
	pool := worker.NewPool(5, trackerService)
	pool.Start()

	// Running the tracker in different goroutine
	// so it doesn't blocking the HTTP Server
	interval, _ := strconv.Atoi(cfg.TrackerInterval)
	go pool.Run(trackerService, interval)

	// run the HTTP Server
	log.Printf("Server Running in http://localhost:%s\n", cfg.AppPort)
	err := http.ListenAndServe(":" + cfg.AppPort, nil)
	if err != nil {
		log.Fatal("Error Server: ", err)
	}
}