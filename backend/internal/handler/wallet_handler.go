package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/Son-VA/ASonBet/backend/internal/middleware"
	"github.com/Son-VA/ASonBet/backend/internal/repository"
	"github.com/Son-VA/ASonBet/backend/internal/service"
)

// WalletHandler : Handle HTTP requests for faucet relief, top-up orders, and webhooks.
type WalletHandler struct {
	walletService *service.WalletService
}

// NewWalletHandler : Create a new WalletHandler instance.
func NewWalletHandler(walletService *service.WalletService) *WalletHandler {
	return &WalletHandler{walletService: walletService}
}

type createTopUpRequest struct {
	Amount int64 `json:"amount"`
}

type webhookRequest struct {
	OrderID      string `json:"order_id"`
	ProviderTxID string `json:"provider_tx_id"`
	Status       string `json:"status"`
	Signature    string `json:"signature"`
}

// ClaimFaucet : Grant free relief coins to an eligible low-balance user.
func (h *WalletHandler) ClaimFaucet(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	entry, err := h.walletService.ClaimFaucet(r.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrFaucetNotEligible) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"ledger_entry": entry})
}

// CreateTopUp : Create a pending top-up order and return a simulated signature for testing.
func (h *WalletHandler) CreateTopUp(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createTopUpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	order, err := h.walletService.CreateTopUpOrder(r.Context(), userID, req.Amount)
	if err != nil {
		if errors.Is(err, service.ErrInvalidTopUpAmount) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	// Generate simulated provider tx ID and signature so the frontend checkout page can trigger the webhook
	simTxID := "SIM_" + uuid.NewString()[:8]
	simSignature := h.walletService.SignWebhookPayload(order.ID, simTxID, "SUCCESS")

	writeJSON(w, http.StatusCreated, map[string]any{
		"order":               order,
		"simulated_tx_id":     simTxID,
		"simulated_signature": simSignature,
	})
}

// HandleWebhook : Receive payment confirmation webhook and settle the top-up order.
func (h *WalletHandler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	var req webhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	order, err := h.walletService.ProcessWebhook(
		r.Context(),
		req.OrderID,
		req.ProviderTxID,
		req.Status,
		req.Signature,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidWebhookSignature):
			writeError(w, http.StatusUnauthorized, err.Error())
		case errors.Is(err, repository.ErrOrderNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, repository.ErrOrderAlreadyProcessed):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"order": order})
}
