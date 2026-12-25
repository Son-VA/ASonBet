package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Son-VA/ASonBet/backend/internal/game/core"
	"github.com/Son-VA/ASonBet/backend/internal/game/mines"
	"github.com/Son-VA/ASonBet/backend/internal/middleware"
	"github.com/Son-VA/ASonBet/backend/internal/repository"
)

// MinesHandler : Handle HTTP API endpoints for the multi-mode Mines game.
type MinesHandler struct {
	minesService *mines.Service
}

// NewMinesHandler : Create a new MinesHandler instance.
func NewMinesHandler(minesService *mines.Service) *MinesHandler {
	return &MinesHandler{minesService: minesService}
}

type startMinesRequest struct {
	Rows       int    `json:"rows"`
	Cols       int    `json:"cols"`
	MineCount  int    `json:"mine_count"`
	BetAmount  int64  `json:"bet_amount"`
	ClientSeed string `json:"client_seed"`
}

type revealTileRequest struct {
	TileIndex *int `json:"tile_index"`
}

// GetModes : Return supported preset Mines board modes and custom grid limits.
func (h *MinesHandler) GetModes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"modes":         mines.PresetModes(),
		"min_dimension": mines.MinDimension,
		"max_dimension": mines.MaxDimension,
	})
}

// GetState : Return the authenticated player's active Mines session if one exists.
func (h *MinesHandler) GetState(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	session, err := h.minesService.GetActiveSession(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"session": session})
}

// StartGame : Start a new Mines round with custom or preset board dimensions.
func (h *MinesHandler) StartGame(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req startMinesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	cfg := mines.BoardConfig{
		Rows:      req.Rows,
		Cols:      req.Cols,
		MineCount: req.MineCount,
	}
	session, balanceAfter, err := h.minesService.StartGame(r.Context(), userID, cfg, req.BetAmount, req.ClientSeed)
	if err != nil {
		switch {
		case errors.Is(err, mines.ErrInvalidBoardConfig),
			errors.Is(err, mines.ErrClientSeedTooLong),
			errors.Is(err, core.ErrInvalidBetAmount),
			errors.Is(err, repository.ErrInsufficientBalance):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, mines.ErrSessionAlreadyActive):
			writeError(w, http.StatusConflict, err.Error())
		case errors.Is(err, mines.ErrSessionBusy):
			writeError(w, http.StatusTooManyRequests, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"session":       session,
		"balance_after": balanceAfter,
	})
}

// RevealTile : Open a single tile on the active Mines board.
func (h *MinesHandler) RevealTile(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req revealTileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.TileIndex == nil {
		writeError(w, http.StatusBadRequest, "tile_index is required")
		return
	}

	session, balanceAfter, err := h.minesService.RevealTile(r.Context(), userID, *req.TileIndex)
	if err != nil {
		switch {
		case errors.Is(err, mines.ErrNoActiveSession):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, mines.ErrInvalidTileIndex),
			errors.Is(err, mines.ErrTileAlreadyRevealed):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, mines.ErrSessionBusy):
			writeError(w, http.StatusTooManyRequests, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	resp := map[string]any{"session": session}
	if balanceAfter != nil {
		resp["balance_after"] = *balanceAfter
	}
	writeJSON(w, http.StatusOK, resp)
}

// CashOut : End the active Mines round early and pay out the current multiplier.
func (h *MinesHandler) CashOut(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	session, balanceAfter, err := h.minesService.CashOut(r.Context(), userID)
	if err != nil {
		switch {
		case errors.Is(err, mines.ErrNoActiveSession):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, mines.ErrNoTilesRevealed):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, mines.ErrSessionBusy):
			writeError(w, http.StatusTooManyRequests, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"session":       session,
		"balance_after": balanceAfter,
	})
}
