package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/Son-VA/ASonBet/backend/internal/model"
	"github.com/Son-VA/ASonBet/backend/internal/repository"
	"github.com/google/uuid"
)

const (
	faucetThreshold int64 = 1000
	faucetRewards   int64 = 5000
)

var (
	ErrFaucetNotEligible       = errors.New("balance must be below 1000 coins to claim relief fund")
	ErrInvalidWebhookSignature = errors.New("invalid webhook signature")
	ErrInvalidTopUpAmount      = errors.New("top up amount must be between 1000 and 10000000")
)

// WalletService : Handle virtual currency faucet, top-up orders and webhooks
type WalletService struct {
	userRepo      *repository.UserRepository
	paymentRepo   *repository.PaymentRepository
	webhookSecret []byte
}

// NewWalletService : Create a new WalletService instance
func NewWalletService(
	userRepo *repository.UserRepository,
	paymentRepo *repository.PaymentRepository,
	webhookSecret string,
) *WalletService {
	return &WalletService{
		userRepo:      userRepo,
		paymentRepo:   paymentRepo,
		webhookSecret: []byte(webhookSecret),
	}
}

// ClaimFaucet : Grant free relief coins if the player's balance is below the threshold
func (s *WalletService) ClaimFaucet(ctx context.Context, userID string) (*model.LedgerEntry, error) {
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user.Balance >= faucetThreshold {
		return nil, ErrFaucetNotEligible
	}

	desc := "Startup relief faucet claim"
	entry, err := s.userRepo.AdjustBalanceWithLedger(
		ctx,
		userID,
		faucetRewards,
		model.EntryTypeFaucet,
		nil,
		&desc,
	)
	if err != nil {
		return nil, err
	}

	return entry, nil
}

// CreateTopUpOrder : Initialize a pending top-up order for simulated checkout
func (s *WalletService) CreateTopUpOrder(ctx context.Context, userID string, amount int64) (*model.PaymentOrder, error) {
	if amount < 1000 || amount > 10000000 {
		return nil, ErrInvalidTopUpAmount
	}

	idempotencyKey := uuid.NewString()
	order, err := s.paymentRepo.CreateOrder(ctx, userID, idempotencyKey, amount)
	if err != nil {
		return nil, err
	}

	return order, nil
}

// SignWebhookPayload : Generate an HMAC-SHA256 hex signature for webhook verification
func (s *WalletService) SignWebhookPayload(orderID, providerTxID, status string) string {
	rawMessage := fmt.Sprintf("%s:%s:%s", orderID, providerTxID, status)
	mac := hmac.New(sha256.New, s.webhookSecret)
	mac.Write([]byte(rawMessage))
	return hex.EncodeToString(mac.Sum(nil))
}

// ProcessWebhook : Verify HMAC signature and settle a completed payment order
func (s *WalletService) ProcessWebhook(
	ctx context.Context,
	orderID string,
	providerTxID string,
	status string,
	signature string,
) (*model.PaymentOrder, error) {
	// Recompute the expected HMAC-SHA256 signature using the shared secret
	expectedSig := s.SignWebhookPayload(orderID, providerTxID, status)

	// Compare sigs in constant time to prevent timing attacks
	if !hmac.Equal([]byte(signature), []byte(expectedSig)) {
		return nil, ErrInvalidWebhookSignature
	}

	if status != string(model.PaymentStatusSuccess) {
		return nil, fmt.Errorf("unsupported webhook status %s", status)
	}

	// Settle the order idempotently in PGSQL
	order, err := s.paymentRepo.CompleteOrderSuccess(ctx, orderID, providerTxID)
	if err != nil {
		return nil, err
	}

	return order, nil
}
