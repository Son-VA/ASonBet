package core

import (
	"context"
	"errors"
	"fmt"

	"github.com/Son-VA/ASonBet/backend/internal/model"
	"github.com/Son-VA/ASonBet/backend/internal/repository"
)

var ErrInvalidBetAmount = errors.New("bet amount must be greater than zero")

// SettlementService : Provide standardized bet deduction and win payout operations for all games.
type SettlementService struct {
	userRepo *repository.UserRepository
}

// NewSettlementService : Create a new SettlementService instance.
func NewSettlementService(userRepo *repository.UserRepository) *SettlementService {
	return &SettlementService{userRepo: userRepo}
}

// PlaceBet : Deduct bet amount from user balance and record a BET entry in the ledger.
func (s *SettlementService) PlaceBet(
	ctx context.Context,
	userID string,
	gameName string,
	roundID string,
	betAmount int64,
) (*model.LedgerEntry, error) {
	if betAmount <= 0 {
		return nil, ErrInvalidBetAmount
	}

	desc := fmt.Sprintf("Bet placed in %s", gameName)
	// Pass negative betAmount to deduct from balance atomically
	return s.userRepo.AdjustBalanceWithLedger(
		ctx,
		userID,
		-betAmount,
		model.EntryTypeBet,
		&roundID,
		&desc,
	)
}

// PayoutWin : Credit winning payout to user balance and record a WIN entry in the ledger.
func (s *SettlementService) PayoutWin(
	ctx context.Context,
	userID string,
	gameName string,
	roundID string,
	winAmount int64,
) (*model.LedgerEntry, error) {
	if winAmount <= 0 {
		return nil, nil
	}

	desc := fmt.Sprintf("Win payout from %s", gameName)
	return s.userRepo.AdjustBalanceWithLedger(
		ctx,
		userID,
		winAmount,
		model.EntryTypeWin,
		&roundID,
		&desc,
	)
}
