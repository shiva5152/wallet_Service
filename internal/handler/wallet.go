package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/wallet-service/internal/repository"
	"github.com/wallet-service/internal/service"
)

// WalletHandler handles wallet HTTP endpoints.
type WalletHandler struct {
	wallet *service.WalletService
	asset  *repository.AssetRepository
}

// NewWalletHandler returns a new WalletHandler.
func NewWalletHandler(wallet *service.WalletService, asset *repository.AssetRepository) *WalletHandler {
	return &WalletHandler{wallet: wallet, asset: asset}
}

// TopupRequest is the JSON body for topup.
type TopupRequest struct {
	UserID      int64 `json:"user_id"`
	AssetTypeID int64 `json:"asset_type_id"`
	Amount      int64 `json:"amount"`
}

// BonusRequest is the JSON body for bonus.
type BonusRequest struct {
	UserID      int64 `json:"user_id"`
	AssetTypeID int64 `json:"asset_type_id"`
	Amount      int64 `json:"amount"`
}

// SpendRequest is the JSON body for spend.
type SpendRequest struct {
	UserID      int64  `json:"user_id"`
	AssetTypeID int64  `json:"asset_type_id"`
	Amount      int64  `json:"amount"`
	Reference   string `json:"reference"`
}

// IdempotencyKeyHeader is the header name for idempotency key.
const IdempotencyKeyHeader = "Idempotency-Key"

func (h *WalletHandler) Topup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	key := r.Header.Get(IdempotencyKeyHeader)
	if key == "" {
		respondErr(w, "missing Idempotency-Key header", http.StatusBadRequest)
		return
	}
	var req TopupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	tx, err := h.wallet.Topup(r.Context(), key, req.UserID, req.AssetTypeID, req.Amount)
	if err != nil {
		respondServiceErr(w, err)
		return
	}
	respondJSON(w, http.StatusOK, tx)
}

func (h *WalletHandler) Bonus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	key := r.Header.Get(IdempotencyKeyHeader)
	if key == "" {
		respondErr(w, "missing Idempotency-Key header", http.StatusBadRequest)
		return
	}
	var req BonusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	tx, err := h.wallet.Bonus(r.Context(), key, req.UserID, req.AssetTypeID, req.Amount)
	if err != nil {
		respondServiceErr(w, err)
		return
	}
	respondJSON(w, http.StatusOK, tx)
}

func (h *WalletHandler) Spend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	key := r.Header.Get(IdempotencyKeyHeader)
	if key == "" {
		respondErr(w, "missing Idempotency-Key header", http.StatusBadRequest)
		return
	}
	var req SpendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondErr(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	tx, err := h.wallet.Spend(r.Context(), key, req.UserID, req.AssetTypeID, req.Amount, req.Reference)
	if err != nil {
		respondServiceErr(w, err)
		return
	}
	respondJSON(w, http.StatusOK, tx)
}

func (h *WalletHandler) Balance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	userID, _ := strconv.ParseInt(q.Get("user_id"), 10, 64)
	assetTypeID, _ := strconv.ParseInt(q.Get("asset_type_id"), 10, 64)
	if userID == 0 || assetTypeID == 0 {
		respondErr(w, "user_id and asset_type_id required", http.StatusBadRequest)
		return
	}
	bal, err := h.wallet.Balance(r.Context(), userID, assetTypeID)
	if err != nil {
		respondServiceErr(w, err)
		return
	}
	if at, _ := h.asset.GetByID(assetTypeID); at != nil {
		bal.AssetCode = at.Code
	}
	respondJSON(w, http.StatusOK, bal)
}

func respondJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func respondErr(w http.ResponseWriter, msg string, status int) {
	respondJSON(w, status, map[string]string{"error": msg})
}

func respondServiceErr(w http.ResponseWriter, err error) {
	switch {
	case err == repository.ErrAccountNotFound:
		respondErr(w, "account not found", http.StatusNotFound)
	case err == service.ErrInsufficientBalance:
		respondErr(w, "insufficient balance", http.StatusUnprocessableEntity)
	case err == service.ErrInvalidAmount:
		respondErr(w, "amount must be positive", http.StatusBadRequest)
	default:
		respondErr(w, err.Error(), http.StatusInternalServerError)
	}
}
