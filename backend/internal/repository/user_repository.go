package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Son-VA/ASonBet/backend/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Domain-specific errors returned by the repository layer
var (
	ErrUserNotFound        = errors.New("user not found")
	ErrDuplicatedUser      = errors.New("username or email already exists")
	ErrInsufficientBalance = errors.New("insufficient balance")
)

// UserRepository : Handle PGSQL operations for users & ledger entries
type UserRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository : Create a new UserRepository instance with a db pool
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) CreateUser(ctx context.Context, username, email, passwordHash string, initialBalance int64, isBot bool) (*model.User, error) {
	query := `
		INSERT INTO users (username, email, password_hash, balance, is_bot)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, username, email, password_hash, balance, is_bot, created_at, updated_at
	`

	var user model.User
	err := r.pool.QueryRow(ctx, query, username, email, passwordHash, initialBalance, isBot).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.Balance,
		&user.IsBot,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		// Check PGSQL unique constraint violation error code (23505
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicatedUser
		}
		return nil, fmt.Errorf("create user failed: %w", err)
	}

	return &user, nil
}

// GetUserByName : Retrieve a user record by their unique username
func (r *UserRepository) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {
	query := `
		SELECT id, username, email, password_hash, balance, is_bot, created_at, updated_at
		FROM users
		WHERE username = $1
	`

	var user model.User
	err := r.pool.QueryRow(ctx, query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.Balance,
		&user.IsBot,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("get user by username failed: %w", err)
	}

	return &user, nil
}

// GetUserByID : Retrieve a user record by their unique UUID
func (r *UserRepository) GetUserByID(ctx context.Context, userID string) (*model.User, error) {
	query := `
		SELECT id, username, email, password_hash, balance, is_bot, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var user model.User
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.Balance,
		&user.IsBot,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("get user by id failed: %w", err)
	}

	return &user, nil
}

// AdjustBalanceWithLedger : Atomically update user balance and append an immutable ledger entry.
func (r *UserRepository) AdjustBalanceWithLedger(
	ctx context.Context,
	userID string,
	deltaAmount int64,
	entryType model.EntryType,
	referenceID *string,
	description *string,
) (*model.LedgerEntry, error) {
	// 1. Begin a database transaction
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction failed: %w", err)
	}
	// Rollback automatically if the function exits before tx.Commit() is called
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// 2. Lock the user row (FOR UPDATE) to prevent concurrent race conditions
	var currentBalance int64
	lockQuery := `SELECT balance FROM users WHERE id = $1 FOR UPDATE`
	err = tx.QueryRow(ctx, lockQuery, userID).Scan(&currentBalance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("lock user balance failed: %w", err)
	}

	// 3. Calculate and verify the new balance
	newBalance := currentBalance + deltaAmount
	if newBalance < 0 {
		return nil, ErrInsufficientBalance
	}

	// 4. Update the user's current balance
	updateQuery := `UPDATE users SET balance = $1, updated_at = NOW() WHERE id = $2`
	if _, err := tx.Exec(ctx, updateQuery, newBalance, userID); err != nil {
		return nil, fmt.Errorf("update user balance failed: %w", err)
	}

	// 5. Insert an immutable record into ledger_entries
	ledgerQuery := `
		INSERT INTO ledger_entries (user_id, amount, balance_after, entry_type, reference_id, description)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, user_id, amount, balance_after, entry_type, reference_id, description, created_at
	`
	var entry model.LedgerEntry
	err = tx.QueryRow(ctx, ledgerQuery, userID, deltaAmount, newBalance, entryType, referenceID, description).Scan(
		&entry.ID,
		&entry.UserID,
		&entry.Amount,
		&entry.BalanceAfter,
		&entry.EntryType,
		&entry.ReferenceID,
		&entry.Description,
		&entry.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert ledger entry failed: %w", err)
	}

	// 6. Commit all changes permanently
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit transaction failed: %w", err)
	}

	return &entry, nil
}
