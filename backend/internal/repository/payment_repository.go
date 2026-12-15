package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Son-VA/ASonBet/backend/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrOrderNotFound         = errors.New("payment order not found")
	ErrOrderAlreadyProcessed = errors.New("order already processed")
)

// PaymentRepository : Handle PGSQL operations for simulated orders
type PaymentRepository struct {
	pool *pgxpool.Pool
}

// NewPaymentRepository : Create a new PaymentRepository instance.
func NewPaymentRepository(pool *pgxpool.Pool) *PaymentRepository {
	return &PaymentRepository{pool: pool}
}

// CreateOrder : Insert a new pending top-up order into payment_orders
func (r *PaymentRepository) CreateOrder(ctx context.Context, userID, idempotencyKey string, amount int64) (*model.PaymentOrder, error) {
	query := `
		INSERT INTO payment_orders (user_id, idempotency_key, amount, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_id, idempotency_key, amount, status, provider_tx_id, created_at, updated_at
	`

	var order model.PaymentOrder
	err := r.pool.QueryRow(ctx, query, userID, idempotencyKey, amount, model.PaymentStatusPending).Scan(
		&order.ID,
		&order.UserID,
		&order.IdempotencyKey,
		&order.Amount,
		&order.Status,
		&order.ProviderTxID,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create payment order failed: %w", err)
	}

	return &order, nil
}

// CompleteOrderSuccess : Atomically mark an order as SUCCESS, credit user balance and record a ledger entry
func (r *PaymentRepository) CompleteOrderSuccess(ctx context.Context, orderID, providerTxID string) (*model.PaymentOrder, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin payment transaction failed: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// 1. Lock the payment order row to guarantee idempotency
	var order model.PaymentOrder
	lockOrderQuery := `
		SELECT id, user_id, idempotency_key, amount, status, provider_tx_id, created_at, updated_at
		FROM payment_orders
		WHERE id = $1
		FOR UPDATE
	`
	err = tx.QueryRow(ctx, lockOrderQuery, orderID).Scan(
		&order.ID,
		&order.UserID,
		&order.IdempotencyKey,
		&order.Amount,
		&order.Status,
		&order.ProviderTxID,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("lock payment order failed: %w", err)
	}

	// 2. Reject if the order is no longer PENDING (prevents double-crediting)
	if order.Status != model.PaymentStatusPending {
		return &order, ErrOrderAlreadyProcessed
	}

	// 3. Update order status to SUCCESS
	updateOrderQuery := `
		UPDATE payment_orders
		SET status = $1, provider_tx_id = $2, updated_at = NOW()
		WHERE id = $3
		RETURNING status, provider_tx_id, updated_at
	`
	err = tx.QueryRow(ctx, updateOrderQuery, model.PaymentStatusSuccess, providerTxID, order.ID).Scan(
		&order.Status,
		&order.ProviderTxID,
		&order.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("update payment order status failed: %w", err)
	}

	// 4. Lock user row and add top-up amount to balance
	var currentBalance int64
	if err := tx.QueryRow(ctx, `SELECT balance FROM users WHERE id = $1 FOR UPDATE`, order.UserID).Scan(&currentBalance); err != nil {
		return nil, fmt.Errorf("lock user for deposit failed: %w", err)
	}

	newBalance := currentBalance + order.Amount
	if _, err := tx.Exec(ctx, `UPDATE users SET balance = $1, updated_at = NOW() WHERE id = $2`, newBalance, order.UserID); err != nil {
		return nil, fmt.Errorf("credit user balance failed: %w", err)
	}

	// 5. Record deposit in ledger_entries
	desc := "Top-up"
	ledgerQuery := `
		INSERT INTO ledger_entries (user_id, amount, balance_after, entry_type, reference_id, description)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	if _, err := tx.Exec(ctx, ledgerQuery, order.UserID, order.Amount, newBalance, model.EntryTypeDeposit, order.ID, &desc); err != nil {
		return nil, fmt.Errorf("insert deposit ledger failed: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit payment transaction failed: %w", err)
	}

	return &order, nil
}
