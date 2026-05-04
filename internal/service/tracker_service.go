package service

import (
	"encoding/json"
	"fmt"
	"go-blockchain-tracker/internal/model"
	"go-blockchain-tracker/internal/repository"
	"log"
	"net/http"
	"strconv"
	"time"
)

type TrackerService struct {
	WalletRepo 		*repository.WalletRepository
	TransactionRepo *repository.TransactionRepository
	APIKey			string
	BaseURL 		string
}

func NewTrackerService(walletRepo *repository.WalletRepository, 
	transactionRepo *repository.TransactionRepository, 
	apiKey string, 
	baseURL string,
) *TrackerService {
	return &TrackerService{
		WalletRepo: walletRepo,
		TransactionRepo: transactionRepo,
		APIKey: apiKey,
		BaseURL: baseURL,
	}
}

// etherscanResponse is a struct that holds the response from the Etherscan API
type etherscanResponse struct {
	Status string `json:"status"`
	Message string `json:"message"`
	Result json.RawMessage `json:"result"`
}

// etherscanTx is a struct that hold 1 transaction data from Etherscan
type etherscanTx struct {
	Hash string `json:"hash"`
	From  string `json:"from"`
	To string `json:"to"`
	Value string `json:"value"`			// in wei(the smallest unit in etherium), need to be converted
	GasUsed string `json:"gasUsed"`
	IsError string `json:"isError"` 	// "0" = succes, "1" = failed
	TimeStamp string `json:"timeStamp"` //unix timestamp
}

// FetchAndSave fetches transactions from the Etherscan API and saves them to the database.
func (s *TrackerService) FetchAndSave(wallet model.Wallet) {
	log.Printf("Fetching transaction for wallet: %s (%s)\n", wallet.Label, wallet.Address)

	// create a URL to the Etherscan API
	url := fmt.Sprintf(
    "%s?chainid=1&module=account&action=txlist&address=%s&startblock=0&endblock=99999999&sort=desc&apikey=%s",
    s.BaseURL,
    wallet.Address,
    s.APIKey,
)

	// send HTTP GET request to Etherscan
	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Fail to fetch wallet %s: %v\n", wallet.Address, err)
		return
	}
	defer resp.Body.Close()

	// parse response JSON to struct etherscanResponse
	
	var ethResp etherscanResponse
	err = json.NewDecoder(resp.Body).Decode(&ethResp)
	if err != nil {
		log.Printf("fail to parse response wallet %s: %v\n", wallet.Address, err)
		return
	}

	// check if response from etherscan is succesful
	if ethResp.Status != "1" {
		log.Printf("Etherscan error - Status: %s, Message: %s, Result: %s\n", 
        ethResp.Status, 
        ethResp.Message,
        string(ethResp.Result), // ← tambah ini
    )
		return
	}


	var txList []etherscanTx
	err = json.Unmarshal(ethResp.Result, &txList)
	if err != nil {
		log.Printf("fail to parse wallet transaction %s: %v\n", wallet.Address, err)
		return
	}

	// loop every transaction and save to database
	for _, tx := range txList {
		valueWei, _ := strconv.ParseFloat(tx.Value, 64)
		valueEth := valueWei / 1e18

		gasUsed, _ := strconv.ParseInt(tx.GasUsed, 10, 64)

		unixTime, _ := strconv.ParseInt(tx.TimeStamp, 10, 64)
		timestamp := time.Unix(unixTime, 0)

		status := "success"
		if tx.IsError == "1" {
			status = "failed"
		}

		transaction := model.Transaction{
			WalletID:  wallet.ID,
			TxHash:    tx.Hash,
			FromAddr:  tx.From,
			ToAddr:    tx.To,
			Value:     valueEth,
			GasUsed:   gasUsed,
			Status:    status,
			Timestamp: timestamp,
		}

		err := s.TransactionRepo.Save(transaction)
		if err != nil {
			log.Printf("Gagal simpan transaksi %s: %v\n", tx.Hash, err)
		}
	}
	log.Printf("Finishing fetching %d transaction for wallet %s\n", len(txList), wallet.Address)
}

// TrackAll retrieves all wallets and fetches their transaction one by one
// this function will be called by the worker
func (s *TrackerService) TrackAll() {
	wallets, err := s.WalletRepo.GetAll()
	if err != nil {
		log.Println("Failed to retrieve the list from the wallet: ", err)
		return
	}

	if len(wallets) == 0 {
		log.Println("No wallets need to be tracked")
		return
	}

	log.Printf("Starting to Track %d wallets...\n", len(wallets))

	// for now, its still one at a time
	// later, in worker/pool.go, we'll change it to run concurrently (concurrent)
	for _, wallet := range wallets {
		s.FetchAndSave(wallet)
	}
}