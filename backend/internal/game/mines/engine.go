package mines

import (
	"errors"
	"math"

	"github.com/Son-VA/ASonBet/backend/internal/game/core"
)

const (
	MinDimension = 2
	MaxDimension = 10
)

var (
	ErrInvalidBoardConfig = errors.New("invalid board dimensions or mine count")
	ErrInvalidTileIndex   = errors.New("tile index is out of range")
)

// BoardConfig : Define the grid dimensions and mine count for a Mines round.
type BoardConfig struct {
	Rows      int `json:"rows"`
	Cols      int `json:"cols"`
	MineCount int `json:"mine_count"`
}

// ModePreset : Describe a predefined Mines grid option shown to players.
type ModePreset struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Rows        int    `json:"rows"`
	Cols        int    `json:"cols"`
	DefaultMine int    `json:"default_mine"`
	MinMines    int    `json:"min_mines"`
	MaxMines    int    `json:"max_mines"`
}

// Engine : Compute mine placements, dynamic multipliers, and payouts for any grid size.
type Engine struct {
	HouseEdge     float64
	MaxMultiplier float64
}

// NewEngine : Create a new Mines Engine with custom edge and multiplier cap.
func NewEngine(houseEdge, maxMultiplier float64) *Engine {
	return &Engine{
		HouseEdge:     houseEdge,
		MaxMultiplier: maxMultiplier,
	}
}

// NewDefaultEngine : Create a Mines Engine with 1% edge and 10000x multiplier cap.
func NewDefaultEngine() *Engine {
	return NewEngine(0.01, 10000.00)
}

// PresetModes : Return standard playable board presets without locking the engine to 5x5.
func PresetModes() []ModePreset {
	sizes := []struct {
		id          string
		label       string
		rows        int
		cols        int
		defaultMine int
	}{
		{id: "3x3", label: "3x3 (Mini)", rows: 3, cols: 3, defaultMine: 2},
		{id: "4x4", label: "4x4 (Nhanh)", rows: 4, cols: 4, defaultMine: 3},
		{id: "5x5", label: "5x5 (Chuẩn)", rows: 5, cols: 5, defaultMine: 3},
		{id: "6x6", label: "6x6 (Rộng)", rows: 6, cols: 6, defaultMine: 5},
		{id: "8x8", label: "8x8 (Khó)", rows: 8, cols: 8, defaultMine: 10},
	}

	modes := make([]ModePreset, 0, len(sizes))
	for _, s := range sizes {
		total := s.rows * s.cols
		modes = append(modes, ModePreset{
			ID:          s.id,
			Label:       s.label,
			Rows:        s.rows,
			Cols:        s.cols,
			DefaultMine: s.defaultMine,
			MinMines:    1,
			MaxMines:    total - 1,
		})
	}
	return modes
}

// ValidateConfig : Ensure board dimensions stay within safe bounds and leave at least one safe tile.
func ValidateConfig(cfg BoardConfig) error {
	if cfg.Rows < MinDimension || cfg.Rows > MaxDimension || cfg.Cols < MinDimension || cfg.Cols > MaxDimension {
		return ErrInvalidBoardConfig
	}
	total := cfg.Rows * cfg.Cols
	if cfg.MineCount < 1 || cfg.MineCount >= total {
		return ErrInvalidBoardConfig
	}
	return nil
}

// TotalTiles : Return the total number of tiles on the board.
func TotalTiles(cfg BoardConfig) int {
	return cfg.Rows * cfg.Cols
}

// MaxSafeTiles : Return how many safe tiles exist on the board.
func MaxSafeTiles(cfg BoardConfig) int {
	return TotalTiles(cfg) - cfg.MineCount
}

// GenerateMinePositions : Place MineCount mines deterministically across a 1D boolean slice.
func (e *Engine) GenerateMinePositions(cfg BoardConfig, serverSeed, clientSeed string, nonce int64) []bool {
	total := TotalTiles(cfg)
	indices := make([]int, total)
	for i := 0; i < total; i++ {
		indices[i] = i
	}

	// Partial Fisher-Yates shuffle: only randomize the first MineCount slots
	for i := 0; i < cfg.MineCount; i++ {
		j := i + core.ComputeRandomInt(serverSeed, clientSeed, nonce, i, total-i)
		indices[i], indices[j] = indices[j], indices[i]
	}

	mines := make([]bool, total)
	for i := 0; i < cfg.MineCount; i++ {
		mines[indices[i]] = true
	}
	return mines
}

// ExtractMineIndices : Return sorted tile indices that contain mines for post-round reveal.
func ExtractMineIndices(minePositions []bool) []int {
	indices := make([]int, 0)
	for idx, isMine := range minePositions {
		if isMine {
			indices = append(indices, idx)
		}
	}
	return indices
}

// ComputeMultiplier : Calculate the exact payout multiplier after revealing safeRevealed tiles.
func (e *Engine) ComputeMultiplier(cfg BoardConfig, safeRevealed int) float64 {
	if safeRevealed <= 0 {
		return 1.00
	}
	maxSafe := MaxSafeTiles(cfg)
	if safeRevealed > maxSafe {
		return 0
	}

	total := TotalTiles(cfg)
	fairMult := 1.0
	// Multiply step-by-step to avoid factorial overflow on large boards (e.g., 10x10)
	for i := 0; i < safeRevealed; i++ {
		fairMult *= float64(total-i) / float64(maxSafe-i)
	}

	raw := fairMult * (1.0 - e.HouseEdge)
	mult := math.Floor(raw*100) / 100
	if mult < 1.00 {
		return 1.00
	}
	if mult > e.MaxMultiplier {
		return e.MaxMultiplier
	}
	return mult
}

// CalculatePayout : Compute exact integer coin payout using hundredths scaling.
func (e *Engine) CalculatePayout(betAmount int64, multiplier float64) int64 {
	if betAmount <= 0 || multiplier < 1.00 {
		return 0
	}
	multiplierX100 := int64(math.Round(multiplier * 100))
	return (betAmount * multiplierX100) / 100
}
