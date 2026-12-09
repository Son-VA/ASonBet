package model

import "time"

// EntryType : Define the category of a financial ledger transaction.
type EntryType string

const (
	EntryTypeFaucet  EntryType = "FAUCET"
	EntryTypeDeposit EntryType = "DEPOSIT"
	EntryTypeBet     EntryType = "BET"
	EntryTypeWin     EntryType = "WIN"
)

// LedgerEntry : Record an immutable balance change for auditing and history tracking.
type LedgerEntry struct {
	ID           string    `json:"id" db:"id"`
	UserID       string    `json:"user_id" db:"user_id"`
	Amount       int64     `json:"amount" db:"amount"`
	BalanceAfter int64     `json:"balance_after" db:"balance_after"`
	EntryType    EntryType `json:"entry_type" db:"entry_type"`
	ReferenceID  *string   `json:"reference_id,omitempty" db:"reference_id"`
	Description  *string   `json:"description,omitempty" db:"description"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}
