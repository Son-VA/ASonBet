package model

import "time"

// PaymentStatus : Define the lifecycle state of a simulated top-up order.
type PaymentStatus string

const (
	PaymentStatusPending PaymentStatus = "PENDING"
	PaymentStatusSuccess PaymentStatus = "SUCCESS"
	PaymentStatusFailed  PaymentStatus = "FAILED"
)

// PaymentOrder : Represent a simulated top-up request processed through ASonPay.
type PaymentOrder struct {
	ID             string        `json:"id" db:"id"`
	UserID         string        `json:"user_id" db:"user_id"`
	IdempotencyKey string        `json:"idempotency_key" db:"idempotency_key"`
	Amount         int64         `json:"amount" db:"amount"`
	Status         PaymentStatus `json:"status" db:"status"`
	ProviderTxID   *string       `json:"provider_tx_id,omitempty" db:"provider_tx_id"`
	CreatedAt      time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at" db:"updated_at"`
}
