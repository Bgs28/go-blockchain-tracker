package worker

import (
	"go-blockchain-tracker/internal/model"
	"go-blockchain-tracker/internal/service"
	"log"
	"sync"
	"time"
)

// Pool is a worker pool that processes wallets concurrently
type Pool struct{
	// number of workers running concurrently
	workerCount int

	// channel as queue of wallets thats need to be procecssed
	// think of it like "conveyor belt"
	jobs chan model.Wallet

	// trackerService for fetch transaksi
	trackerService *service.TrackerService

	// wg for waiting all worker finished
	wg sync.WaitGroup
}

// NewPool() creates a new worker pool
func NewPool(workerCount int, trackerservice *service.TrackerService) *Pool{
	return &Pool{
		workerCount: workerCount,
		jobs: make(chan model.Wallet, 100), //buffer 100 wallet
		trackerService: trackerservice,
	}
}

// Start() running multiple workers at the same time
func (p *Pool) Start() {
	log.Printf("Running %d worker...\n", p.workerCount)

	for i := 0; i < p.workerCount; i ++ {
		p.wg.Add(1)

		// each worker is a goroutine that runs concurrently
		go func(workerID int){
			defer p.wg.Done()

			// the worker continues running as long as there are jobs in
			// if the channel is empty and closed, the worker stops automatically
			for wallet := range p.jobs {
				log.Printf("Worker %d is processing the wallet: %s\n", workerID, wallet.Address)
				p.trackerService.FetchAndSave(wallet)
			}
		}(i + 1 ) // i + 1 so thats worker starts from 1
	}
}

// Submit sends the wallet to the channel for processing by the workers
func (p *Pool) Submit(wallet model.Wallet) {
	p.jobs <- wallet
}

// Stop Closing the channel and wait for all workers to finish
func (p *Pool) Stop(){
	close(p.jobs)
	p.wg.Wait()
	log.Println("All Workers have finished")
}

// Run is the main function that performs periodic tracking
func (p *Pool) Run(trackerService *service.TrackerService, intervalSeconds int) {
	log.Printf("Tracker runs every %d second\n", intervalSeconds)

	// function to submit all wallet to the worker
	track := func(){
		wallets, err := trackerService.WalletRepo.GetAll()
		if err != nil {
			log.Println("Failed to retrieve wallet: ", err)
			return
		}

		if len(wallets) == 0 {
			log.Println("No wallet have been tracked yet")
			return
		}

		log.Printf("Send %d wallet to worker pool...\n", len(wallets))

		// submit each wallet to the channel
		// the worker will immediately retrieve and process it
		for _, wallet := range wallets {
			p.Submit(wallet)
		}
	}

	// Run it immediately the first time without waiting for an interval
	track()

	// run every N second using a Ticker
	ticker := time.NewTicker(time.Duration(intervalSeconds) * time.Second)
	defer ticker.Stop()

	for {
		<-ticker.C //wait until ticker sounds
		track() // run the tracking again
	}

}