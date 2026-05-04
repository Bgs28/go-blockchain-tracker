package handler

import (
	"encoding/json"
	"go-blockchain-tracker/internal/middleware"
	"go-blockchain-tracker/internal/model"
	"go-blockchain-tracker/internal/service"
	"net/http"
	"strconv"
)

type WalletHandler struct {
	WalletService *service.WalletService
}

func NewWalletHandler(walletService *service.WalletService) *WalletHandler {
	return &WalletHandler{
		WalletService: walletService,
	}
}

func (h *WalletHandler) HandleWallet(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetAll(w, r)
	case http.MethodPost:
		h.Create(w, r)
	case http.MethodDelete:
		h.Delete(w, r)
	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

// retrieve all wallets belonging to the currently logged-in user
func (h *WalletHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	
	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	
	wallets, err := h.WalletService.GetAll(userID)
	if err != nil {
		http.Error(w, "Failed to retrieve the wallet", http.StatusInternalServerError)
		return
	}

	if wallets == nil {
		wallets = []model.Wallet{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(wallets)
}

// Create new wallet
func (h *WalletHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Address string  `json:"address"`
		Label 	string  `json:"label"`
		Network string  `json:"network"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	err = h.WalletService.Add(userID, req.Address, req.Label, req.Network)
	if err != nil{
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "wallet has been successfully added ",
	})
}

// Delete user's wallet
func (h *WalletHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	
	idParam := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	err = h.WalletService.Delete(id, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Wallet has been deleted",
	})
}