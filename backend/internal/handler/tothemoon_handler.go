package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Son-VA/ASonBet/backend/internal/game/core"
	"github.com/Son-VA/ASonBet/backend/internal/game/tothemoon"
	"github.com/Son-VA/ASonBet/backend/internal/middleware"
	"github.com/Son-VA/ASonBet/backend/internal/repository"
	"github.com/Son-VA/ASonBet/backend/internal/ws"
)

// ToTheMoonHandler : Handle WebSocket streaming and HTTP actions for To The Moon.
type ToTheMoonHandler struct {
	room     *tothemoon.Room
	hub      *ws.Hub
	userRepo *repository.UserRepository
}

// NewToTheMoonHandler : Create a new ToTheMoonHandler instance.
func NewToTheMoonHandler(
	room *tothemoon.Room,
	hub *ws.Hub,
	userRepo *repository.UserRepository,
) *ToTheMoonHandler {
	return &ToTheMoonHandler{
		room:     room,
		hub:      hub,
		userRepo: userRepo,
	}
}

type moonBetRequest struct {
	Amount int64 `json:"amount"`
}

// StreamWS : Upgrade HTTP request to WebSocket and push the live To The Moon feed.
func (h *ToTheMoonHandler) StreamWS(w http.ResponseWriter, r *http.Request) {
	h.hub.ServeWS(w, r, func() any {
		return h.room.Snapshot()
	})
}

// PlaceBet : Place a virtual coin bet for the authenticated player in the current round.
func (h *ToTheMoonHandler) PlaceBet(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req moonBetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := h.userRepo.GetUserByID(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	bet, balanceAfter, err := h.room.PlaceBet(r.Context(), user.ID, user.Username, req.Amount)
	if err != nil {
		switch {
		case errors.Is(err, core.ErrInvalidBetAmount),
			errors.Is(err, repository.ErrInsufficientBalance),
			errors.Is(err, tothemoon.ErrRoundNotWaiting):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, tothemoon.ErrAlreadyBet):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"bet":           bet,
		"balance_after": balanceAfter,
	})
}

// CashOut : Lock in the current multiplier and credit winnings for the authenticated player.
func (h *ToTheMoonHandler) CashOut(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	bet, balanceAfter, err := h.room.CashOut(r.Context(), userID)
	if err != nil {
		switch {
		case errors.Is(err, tothemoon.ErrRoundNotFlying),
			errors.Is(err, tothemoon.ErrNoActiveBet):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, tothemoon.ErrAlreadyCashedOut):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"bet":           bet,
		"balance_after": balanceAfter,
	})
}
