package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/taufiqkba/wallet-api/internal/auth"
	"github.com/taufiqkba/wallet-api/internal/transaction/domain"
	walletDomain "github.com/taufiqkba/wallet-api/internal/wallet/domain"
)

type amountRequest struct {
	ReferenceID string  `json:"reference_id"`
	Amount      float64 `json:"amount"`
}

//type transactionRequest struct {
//	ReferenceID string  `json:"reference_id"`
//	ToWalletID  string  `json:"to_wallet_id"`
//	Amount      float64 `json:"amount"`
//}

type TransactionHandler struct {
	transactionUseCase domain.TransactionUseCase
	walletUseCase      walletDomain.CreateWalletUseCase
}

func NewTransactionHandler(t domain.TransactionUseCase, w walletDomain.CreateWalletUseCase) *TransactionHandler {
	return &TransactionHandler{
		transactionUseCase: t,
		walletUseCase:      w,
	}
}

// helper for json response
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(body)
	if err != nil {
		return
	}
}

// get wallet_id by user login
func (h *TransactionHandler) resolveWalletID(r *http.Request) (string, error) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		return "", errors.New("user not authenticated or unauthorized")
	}

	wallet, err := h.walletUseCase.GetWallet(r.Context(), userID)
	if err != nil {
		return "", err
	}

	return wallet.ID, nil
}

func (h *TransactionHandler) Deposit(w http.ResponseWriter, r *http.Request) {
	walletID, err := h.resolveWalletID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
	}

	var req amountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	trx, err := h.transactionUseCase.Deposit(r.Context(), walletID, req.ReferenceID, req.Amount)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, trx)
}

func (h *TransactionHandler) Withdraw(w http.ResponseWriter, r *http.Request) {
	walletID, err := h.resolveWalletID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	var req amountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	trx, err := h.transactionUseCase.Widthdraw(r.Context(), walletID, req.ReferenceID, req.Amount)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, trx)
}

func (h *TransactionHandler) Balance(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "user not authenticated or unauthorized", http.StatusUnauthorized)
		return
	}

	wallet, err := h.walletUseCase.GetWallet(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	writeJSON(w, http.StatusOK, wallet)
}

func (h *TransactionHandler) History(w http.ResponseWriter, r *http.Request) {
	walletID, err := h.resolveWalletID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	list, err := h.transactionUseCase.History(r.Context(), walletID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, list)
}

func (h *TransactionHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	panic("implement me")
}
