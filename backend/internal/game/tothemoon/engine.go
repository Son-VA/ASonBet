package tothemoon

import (
	"math"
	"time"

	"github.com/Son-VA/ASonBet/backend/internal/game/core"
)

// RoundPhase : Define the lifecycle state of a To The Moon round.
type RoundPhase string

const (
	PhaseWaiting RoundPhase = "WAITING"
	PhaseFlying  RoundPhase = "FLYING"
	PhaseCrashed RoundPhase = "CRASHED"
)

// CrashEngine : Compute crash points, time-based multipliers, and payouts for To The Moon.
type CrashEngine struct {
	HouseEdge     float64
	GrowthRate    float64
	MaxMultiplier float64
}

// NewCrashEngine : Create a new CrashEngine with standard parody game parameters.
func NewCrashEngine(houseEdge, growthRate, maxMultiplier float64) *CrashEngine {
	return &CrashEngine{
		HouseEdge:     houseEdge,
		GrowthRate:    growthRate,
		MaxMultiplier: maxMultiplier,
	}
}

// NewDefaultCrashEngine : Create a CrashEngine with default 1% edge, 0.08 curve rate, and 1000x cap.
func NewDefaultCrashEngine() *CrashEngine {
	return NewCrashEngine(0.01, 0.08, 1000.00)
}

// ComputeCrashPoint : Derive a deterministic crash multiplier from provably fair seeds.
func (e *CrashEngine) ComputeCrashPoint(serverSeed, clientSeed string, nonce int64) float64 {
	r := core.ComputeRandomFloat(serverSeed, clientSeed, nonce)

	// Trigger an instant crash at 1.00x within the house edge probability band
	if r < e.HouseEdge {
		return 1.00
	}

	// Guard against division by zero if float rounding pushes r to 1.0
	denom := 1.0 - r
	if denom <= 0 {
		return e.MaxMultiplier
	}

	raw := (1.0 - e.HouseEdge) / denom
	crashPoint := math.Floor(raw*100) / 100

	if crashPoint < 1.00 {
		return 1.00
	}
	if crashPoint > e.MaxMultiplier {
		return e.MaxMultiplier
	}
	return crashPoint
}

// ComputeMultiplierAt : Calculate the multiplier at a given elapsed time since takeoff.
func (e *CrashEngine) ComputeMultiplierAt(elapsed time.Duration) float64 {
	if elapsed <= 0 {
		return 1.00
	}

	// Exponential curve: M(t) = e^(GrowthRate * t_seconds)
	raw := math.Exp(e.GrowthRate * elapsed.Seconds())
	mult := math.Floor(raw*100) / 100

	if mult < 1.00 {
		return 1.00
	}
	if mult > e.MaxMultiplier {
		return e.MaxMultiplier
	}
	return mult
}

// ComputeDurationToMultiplier : Calculate how long the rocket takes to reach a target multiplier.
func (e *CrashEngine) ComputeDurationToMultiplier(target float64) time.Duration {
	if target <= 1.00 || e.GrowthRate <= 0 {
		return 0
	}

	// Inverse of exponential curve: t = ln(M) / GrowthRate
	seconds := math.Log(target) / e.GrowthRate
	return time.Duration(seconds * float64(time.Second))
}

// CalculatePayout : Compute exact integer coin payout from a bet amount and multiplier.
func (e *CrashEngine) CalculatePayout(betAmount int64, multiplier float64) int64 {
	if betAmount <= 0 || multiplier < 1.00 {
		return 0
	}

	// Convert to integer hundredths (e.g., 2.45 -> 245) to avoid float truncation bugs
	multiplierX100 := int64(math.Round(multiplier * 100))
	return (betAmount * multiplierX100) / 100
}
