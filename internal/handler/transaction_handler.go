package handler

import (
	"encoding/json"
	"go-blockchain-tracker/internal/middleware"
	"go-blockchain-tracker/internal/model"
	"go-blockchain-tracker/internal/service"
	"net/http"
	"strconv"
)

type TransactionHandler struct {
	TransactionService *service.TransactionService
}

func NewTransactionHandler(transactionService *service.TransactionService) *TransactionHandler {
	return &TransactionHandler{TransactionService: transactionService}
}

func (h *TransactionHandler) HandleTransaction(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetByWalletID(w, r)
	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

// Get all transansaction from specific wallet
func (h *TransactionHandler) GetByWalletID(w http.ResponseWriter, r *http.Request) {
	// Pastikan user sudah login
	_, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// get wallet from query param ?wallet_id=
	walletIDParam := r.URL.Query().Get("wallet_id")
	walletID, err := strconv.Atoi(walletIDParam)
	if err != nil {
		http.Error(w, "Invalid wallet_id", http.StatusBadRequest)
		return
	}

	transactions, err := h.TransactionService.GetByWalletID(walletID)
	if err != nil {
		http.Error(w, "failed to process the transaction", http.StatusInternalServerError)
		return
	}

	if transactions == nil {
		transactions = []model.Transaction{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)
}