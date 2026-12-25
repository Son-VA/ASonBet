package mines

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/Son-VA/ASonBet/backend/internal/game/core"
)

const (
	gameName           = "Mines"
	defaultClientSeed  = "asonbet-public-mines-seed"
	maxClientSeedLen   = 64
	sessionTTL         = 24 * time.Hour
	lockTTL            = 5 * time.Second
	lockReleaseTimeout = 2 * time.Second
)

// SessionStatus : Define the lifecycle state of a Mines session.
type SessionStatus string

const (
	StatusPlaying SessionStatus = "PLAYING"
	StatusWon     SessionStatus = "WON"
	StatusLost    SessionStatus = "LOST"
)

var (
	ErrSessionAlreadyActive = errors.New("an active mines session already exists")
	ErrNoActiveSession      = errors.New("no active mines session found")
	ErrSessionBusy          = errors.New("previous mines action is still processing")
	ErrTileAlreadyRevealed  = errors.New("tile has already been revealed")
	ErrNoTilesRevealed      = errors.New("reveal at least one safe tile before cashing out")
	ErrClientSeedTooLong    = errors.New("client seed must be 64 characters or fewer")
)

// releaseLockScript : Atomically delete a Redis lock key only if its token matches the owner.
var releaseLockScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
	return redis.call("DEL", KEYS[1])
else
	return 0
end
`)

// gameSession : Store the complete server-side Mines state (including secrets) in Redis.
type gameSession struct {
	RoundID       string        `json:"round_id"`
	UserID        string        `json:"user_id"`
	Config        BoardConfig   `json:"config"`
	BetAmount     int64         `json:"bet_amount"`
	Nonce         int64         `json:"nonce"`
	ClientSeed    string        `json:"client_seed"`
	ServerSeed    string        `json:"server_seed"`
	SeedHash      string        `json:"seed_hash"`
	MinePositions []bool        `json:"mine_positions"`
	RevealedTiles []int         `json:"revealed_tiles"`
	Status        SessionStatus `json:"status"`
}

// PublicSession : Expose only safe game state to clients until the round finishes.
type PublicSession struct {
	RoundID           string        `json:"round_id"`
	Status            SessionStatus `json:"status"`
	Rows              int           `json:"rows"`
	Cols              int           `json:"cols"`
	MineCount         int           `json:"mine_count"`
	BetAmount         int64         `json:"bet_amount"`
	Nonce             int64         `json:"nonce"`
	ClientSeed        string        `json:"client_seed"`
	ServerSeedHash    string        `json:"server_seed_hash"`
	RevealedTiles     []int         `json:"revealed_tiles"`
	CurrentMultiplier float64       `json:"current_multiplier"`
	NextMultiplier    float64       `json:"next_multiplier"`
	PotentialPayout   int64         `json:"potential_payout"`
	Payout            int64         `json:"payout"`
	MineIndices       []int         `json:"mine_indices,omitempty"`
	ServerSeed        string        `json:"server_seed,omitempty"`
}

// Service : Coordinate Mines gameplay using Redis sessions and PostgreSQL settlement.
type Service struct {
	engine     *Engine
	settlement *core.SettlementService
	redis      *redis.Client
}

// NewService : Create a new Mines Service instance.
func NewService(engine *Engine, settlement *core.SettlementService, redisClient *redis.Client) *Service {
	return &Service{
		engine:     engine,
		settlement: settlement,
		redis:      redisClient,
	}
}

func sessionKey(userID string) string {
	return "mines:session:" + userID
}

func lockKey(userID string) string {
	return "mines:lock:" + userID
}

func nonceKey(userID string) string {
	return "mines:nonce:" + userID
}

// acquireLock : Acquire a short-lived per-user Redis lock to prevent double-click races.
func (s *Service) acquireLock(ctx context.Context, userID string) (func(), error) {
	key := lockKey(userID)
	token := uuid.NewString()

	ok, err := s.redis.SetNX(ctx, key, token, lockTTL).Result()
	if err != nil {
		return nil, fmt.Errorf("acquire mines lock failed: %w", err)
	}
	if !ok {
		return nil, ErrSessionBusy
	}

	release := func() {
		releaseCtx, cancel := context.WithTimeout(context.Background(), lockReleaseTimeout)
		defer cancel()
		_ = releaseLockScript.Run(releaseCtx, s.redis, []string{key}, token).Err()
	}
	return release, nil
}

// loadSession : Fetch the user's active Mines session from Redis or return ErrNoActiveSession.
func (s *Service) loadSession(ctx context.Context, userID string) (*gameSession, error) {
	raw, err := s.redis.Get(ctx, sessionKey(userID)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrNoActiveSession
		}
		return nil, fmt.Errorf("load mines session failed: %w", err)
	}

	var session gameSession
	if err := json.Unmarshal([]byte(raw), &session); err != nil {
		return nil, fmt.Errorf("decode mines session failed: %w", err)
	}
	return &session, nil
}

// saveSession : Persist the Mines session in Redis with an expiration TTL.
func (s *Service) saveSession(ctx context.Context, session *gameSession) error {
	data, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("encode mines session failed: %w", err)
	}
	if err := s.redis.Set(ctx, sessionKey(session.UserID), data, sessionTTL).Err(); err != nil {
		return fmt.Errorf("save mines session failed: %w", err)
	}
	return nil
}

// toPublicSession : Build a client-safe view that hides mine positions and server seed while playing.
func (s *Service) toPublicSession(session *gameSession, payout int64) *PublicSession {
	revealedCopy := make([]int, len(session.RevealedTiles))
	copy(revealedCopy, session.RevealedTiles)

	safeCount := len(revealedCopy)
	if session.Status == StatusLost && safeCount > 0 {
		// Last clicked tile was a mine; exclude it from the safe multiplier calculation
		safeCount--
	}

	currentMult := s.engine.ComputeMultiplier(session.Config, safeCount)
	if session.Status == StatusLost {
		currentMult = 0
	}

	nextMult := 0.0
	if session.Status == StatusPlaying && safeCount < MaxSafeTiles(session.Config) {
		nextMult = s.engine.ComputeMultiplier(session.Config, safeCount+1)
	}

	potentialPayout := int64(0)
	if session.Status == StatusPlaying && safeCount > 0 {
		potentialPayout = s.engine.CalculatePayout(session.BetAmount, currentMult)
	}

	pub := &PublicSession{
		RoundID:           session.RoundID,
		Status:            session.Status,
		Rows:              session.Config.Rows,
		Cols:              session.Config.Cols,
		MineCount:         session.Config.MineCount,
		BetAmount:         session.BetAmount,
		Nonce:             session.Nonce,
		ClientSeed:        session.ClientSeed,
		ServerSeedHash:    session.SeedHash,
		RevealedTiles:     revealedCopy,
		CurrentMultiplier: currentMult,
		NextMultiplier:    nextMult,
		PotentialPayout:   potentialPayout,
		Payout:            payout,
	}

	// Only reveal secret mine locations and server seed once the round has ended
	if session.Status != StatusPlaying {
		pub.MineIndices = ExtractMineIndices(session.MinePositions)
		pub.ServerSeed = session.ServerSeed
	}
	return pub
}

// GetActiveSession : Return the player's ongoing Mines session or nil if none exists.
func (s *Service) GetActiveSession(ctx context.Context, userID string) (*PublicSession, error) {
	session, err := s.loadSession(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrNoActiveSession) {
			return nil, nil
		}
		return nil, err
	}
	return s.toPublicSession(session, 0), nil
}

// StartGame : Validate settings, deduct the bet, generate mines, and store the session in Redis.
func (s *Service) StartGame(
	ctx context.Context,
	userID string,
	cfg BoardConfig,
	betAmount int64,
	clientSeed string,
) (*PublicSession, int64, error) {
	if err := ValidateConfig(cfg); err != nil {
		return nil, 0, err
	}
	if betAmount <= 0 {
		return nil, 0, core.ErrInvalidBetAmount
	}

	clientSeed = strings.TrimSpace(clientSeed)
	if clientSeed == "" {
		clientSeed = defaultClientSeed
	}
	if len(clientSeed) > maxClientSeedLen {
		return nil, 0, ErrClientSeedTooLong
	}

	release, err := s.acquireLock(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	defer release()

	// Reject if player already has an unfinished round
	if _, err := s.loadSession(ctx, userID); err == nil {
		return nil, 0, ErrSessionAlreadyActive
	} else if !errors.Is(err, ErrNoActiveSession) {
		return nil, 0, err
	}

	serverSeed, err := core.GenerateServerSeed()
	if err != nil {
		return nil, 0, err
	}
	nonce, err := s.redis.Incr(ctx, nonceKey(userID)).Result()
	if err != nil {
		return nil, 0, fmt.Errorf("increment mines nonce failed: %w", err)
	}

	roundID := uuid.NewString()
	entry, err := s.settlement.PlaceBet(ctx, userID, gameName, roundID, betAmount)
	if err != nil {
		return nil, 0, err
	}

	session := &gameSession{
		RoundID:       roundID,
		UserID:        userID,
		Config:        cfg,
		BetAmount:     betAmount,
		Nonce:         nonce,
		ClientSeed:    clientSeed,
		ServerSeed:    serverSeed,
		SeedHash:      core.HashServerSeed(serverSeed),
		MinePositions: s.engine.GenerateMinePositions(cfg, serverSeed, clientSeed, nonce),
		RevealedTiles: make([]int, 0),
		Status:        StatusPlaying,
	}

	if err := s.saveSession(ctx, session); err != nil {
		// Refund bet automatically if Redis fails after PostgreSQL deduction
		_, _ = s.settlement.PayoutWin(context.Background(), userID, gameName, roundID, betAmount)
		return nil, 0, err
	}

	return s.toPublicSession(session, 0), entry.BalanceAfter, nil
}

// RevealTile : Open a tile index, end the round on a mine or full clear, or save progress.
func (s *Service) RevealTile(ctx context.Context, userID string, tileIndex int) (*PublicSession, *int64, error) {
	release, err := s.acquireLock(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	defer release()

	session, err := s.loadSession(ctx, userID)
	if err != nil {
		return nil, nil, err
	}

	if tileIndex < 0 || tileIndex >= TotalTiles(session.Config) {
		return nil, nil, ErrInvalidTileIndex
	}
	if slices.Contains(session.RevealedTiles, tileIndex) {
		return nil, nil, ErrTileAlreadyRevealed
	}

	session.RevealedTiles = append(session.RevealedTiles, tileIndex)

	// 1. Player hit a mine -> round lost, clear active session
	if session.MinePositions[tileIndex] {
		session.Status = StatusLost
		if err := s.redis.Del(ctx, sessionKey(userID)).Err(); err != nil {
			return nil, nil, fmt.Errorf("clear finished mines session failed: %w", err)
		}
		return s.toPublicSession(session, 0), nil, nil
	}

	// 2. Player cleared all safe tiles -> auto-win and credit full payout
	if len(session.RevealedTiles) == MaxSafeTiles(session.Config) {
		mult := s.engine.ComputeMultiplier(session.Config, len(session.RevealedTiles))
		payout := s.engine.CalculatePayout(session.BetAmount, mult)

		entry, err := s.settlement.PayoutWin(ctx, userID, gameName, session.RoundID, payout)
		if err != nil {
			return nil, nil, err
		}

		session.Status = StatusWon
		if err := s.redis.Del(ctx, sessionKey(userID)).Err(); err != nil {
			return nil, &entry.BalanceAfter, fmt.Errorf("clear won mines session failed: %w", err)
		}
		return s.toPublicSession(session, payout), &entry.BalanceAfter, nil
	}

	// 3. Safe tile revealed, game continues
	if err := s.saveSession(ctx, session); err != nil {
		return nil, nil, err
	}
	return s.toPublicSession(session, 0), nil, nil
}

// CashOut : Settle an active Mines session early and credit the current multiplier payout.
func (s *Service) CashOut(ctx context.Context, userID string) (*PublicSession, int64, error) {
	release, err := s.acquireLock(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	defer release()

	session, err := s.loadSession(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	if len(session.RevealedTiles) == 0 {
		return nil, 0, ErrNoTilesRevealed
	}

	mult := s.engine.ComputeMultiplier(session.Config, len(session.RevealedTiles))
	payout := s.engine.CalculatePayout(session.BetAmount, mult)

	// Credit payout in PostgreSQL first so session stays recoverable if DB fails
	entry, err := s.settlement.PayoutWin(ctx, userID, gameName, session.RoundID, payout)
	if err != nil {
		return nil, 0, err
	}

	session.Status = StatusWon
	if err := s.redis.Del(ctx, sessionKey(userID)).Err(); err != nil {
		return nil, entry.BalanceAfter, fmt.Errorf("clear cashed-out mines session failed: %w", err)
	}

	return s.toPublicSession(session, payout), entry.BalanceAfter, nil
}
