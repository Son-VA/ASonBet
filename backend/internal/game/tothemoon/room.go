package tothemoon

import (
	"cmp"
	"context"
	"errors"
	"log"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Son-VA/ASonBet/backend/internal/game/core"
	"github.com/Son-VA/ASonBet/backend/internal/ws"
)

const (
	gameName           = "To The Moon"
	defaultClientSeed  = "asonbet-public-moon-seed"
	waitingDuration    = 5 * time.Second
	waitingTickRate    = 250 * time.Millisecond
	flyingTickRate     = 100 * time.Millisecond
	crashedPause       = 3 * time.Second
	maxHistoryItems    = 15
	maxRecentChatItems = 25
)

var (
	ErrRoundNotWaiting  = errors.New("betting is only allowed during the waiting phase")
	ErrRoundNotFlying   = errors.New("cashout is only allowed while the rocket is flying")
	ErrAlreadyBet       = errors.New("you already placed a bet in this round")
	ErrNoActiveBet      = errors.New("no active bet found in this round")
	ErrAlreadyCashedOut = errors.New("you already cashed out in this round")
)

// PlayerBet : Represent a player or bot wager inside a single To The Moon round.
type PlayerBet struct {
	UserID          string  `json:"-"`
	Username        string  `json:"username"`
	IsBot           bool    `json:"is_bot"`
	BetAmount       int64   `json:"bet_amount"`
	CashedOut       bool    `json:"cashed_out"`
	CashoutMult     float64 `json:"cashout_mult,omitempty"`
	Payout          int64   `json:"payout,omitempty"`
	autoCashoutMult float64
	botProfile      *BotPersonality
}

// HistoryItem : Store the outcome and provably fair proof of a finished round.
type HistoryItem struct {
	RoundID    string  `json:"round_id"`
	CrashPoint float64 `json:"crash_point"`
	ServerSeed string  `json:"server_seed"`
	SeedHash   string  `json:"seed_hash"`
}

// ChatMessage : Represent a parody chat message broadcast to the room.
type ChatMessage struct {
	Username  string `json:"username"`
	Message   string `json:"message"`
	IsBot     bool   `json:"is_bot"`
	Timestamp int64  `json:"timestamp"`
}

// RoomSnapshot : Represent the complete state payload sent on connect or phase change.
type RoomSnapshot struct {
	Type           string        `json:"type"`
	RoundID        string        `json:"round_id"`
	Nonce          int64         `json:"nonce"`
	Phase          RoundPhase    `json:"phase"`
	Multiplier     float64       `json:"multiplier"`
	CrashPoint     float64       `json:"crash_point,omitempty"`
	CountdownMs    int64         `json:"countdown_ms"`
	ServerSeedHash string        `json:"server_seed_hash"`
	ServerSeed     string        `json:"server_seed,omitempty"`
	ViewerCount    int           `json:"viewer_count"`
	Bets           []PlayerBet   `json:"bets"`
	History        []HistoryItem `json:"history"`
	RecentChat     []ChatMessage `json:"recent_chat"`
}

type tickEvent struct {
	Type        string  `json:"type"`
	Multiplier  float64 `json:"multiplier"`
	CountdownMs int64   `json:"countdown_ms,omitempty"`
	ViewerCount int     `json:"viewer_count"`
}

type betsUpdateEvent struct {
	Type string      `json:"type"`
	Bets []PlayerBet `json:"bets"`
}

type chatEventPayload struct {
	Type    string      `json:"type"`
	Message ChatMessage `json:"message"`
}

// Room : Coordinate the To The Moon real-time game loop, players, bots, and broadcasts.
type Room struct {
	engine      *CrashEngine
	botStrategy *BotStrategy
	settlement  *core.SettlementService
	hub         *ws.Hub

	mu             sync.RWMutex
	roundID        string
	nonce          int64
	phase          RoundPhase
	multiplier     float64
	crashPoint     float64
	countdownMs    int64
	serverSeed     string
	serverSeedHash string
	bets           map[string]*PlayerBet
	pendingBets    map[string]bool
	history        []HistoryItem
	recentChat     []ChatMessage
}

// NewRoom : Create a new To The Moon multiplayer game room.
func NewRoom(
	engine *CrashEngine,
	botStrategy *BotStrategy,
	settlement *core.SettlementService,
	hub *ws.Hub,
) *Room {
	return &Room{
		engine:      engine,
		botStrategy: botStrategy,
		settlement:  settlement,
		hub:         hub,
		phase:       PhaseWaiting,
		multiplier:  1.00,
		bets:        make(map[string]*PlayerBet),
		pendingBets: make(map[string]bool),
		history:     make([]HistoryItem, 0, maxHistoryItems),
		recentChat:  make([]ChatMessage, 0, maxRecentChatItems),
	}
}

// Run : Execute the continuous round loop until the server context is canceled.
func (r *Room) Run(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		if !r.runSingleRound(ctx) {
			return
		}
	}
}

// runSingleRound : Drive one complete WAITING -> FLYING -> CRASHED round cycle.
func (r *Room) runSingleRound(ctx context.Context) bool {
	serverSeed, err := core.GenerateServerSeed()
	if err != nil {
		log.Printf("tothemoon generate seed failed: %v", err)
		return sleepWithContext(ctx, time.Second)
	}
	seedHash := core.HashServerSeed(serverSeed)
	roundID := uuid.NewString()

	// 1. Enter WAITING phase
	r.mu.Lock()
	r.nonce++
	nonce := r.nonce
	r.roundID = roundID
	r.phase = PhaseWaiting
	r.multiplier = 1.00
	r.crashPoint = 0
	r.countdownMs = waitingDuration.Milliseconds()
	r.serverSeed = serverSeed
	r.serverSeedHash = seedHash
	r.bets = make(map[string]*PlayerBet)
	r.pendingBets = make(map[string]bool)
	r.mu.Unlock()

	r.hub.Broadcast(r.buildSnapshotLockedOrSafe("phase_change", false))

	roundCtx, cancelBots := context.WithCancel(ctx)
	r.spawnBots(roundCtx, roundID)

	if !r.runWaitingCountdown(ctx) {
		cancelBots()
		return false
	}
	cancelBots()

	// 2. Compute deterministic crash point and enter FLYING phase
	crashPoint := r.engine.ComputeCrashPoint(serverSeed, defaultClientSeed, nonce)
	crashDuration := r.engine.ComputeDurationToMultiplier(crashPoint)

	r.mu.Lock()
	r.phase = PhaseFlying
	r.crashPoint = crashPoint
	r.countdownMs = 0
	r.multiplier = 1.00
	r.mu.Unlock()

	r.hub.Broadcast(r.buildSnapshotLockedOrSafe("phase_change", false))

	if !r.runFlyingLoop(ctx, crashDuration) {
		return false
	}

	// 3. Enter CRASHED phase and reveal server seed for provably fair verification
	r.mu.Lock()
	r.phase = PhaseCrashed
	r.multiplier = crashPoint
	item := HistoryItem{
		RoundID:    roundID,
		CrashPoint: crashPoint,
		ServerSeed: serverSeed,
		SeedHash:   seedHash,
	}
	r.history = append([]HistoryItem{item}, r.history...)
	if len(r.history) > maxHistoryItems {
		r.history = r.history[:maxHistoryItems]
	}

	var earlyCrashBots []BotPersonality
	if crashPoint <= 1.25 {
		for _, bet := range r.bets {
			if bet.IsBot && !bet.CashedOut && bet.botProfile != nil {
				earlyCrashBots = append(earlyCrashBots, *bet.botProfile)
			}
		}
	}
	r.mu.Unlock()

	r.hub.Broadcast(r.buildSnapshotLockedOrSafe("phase_change", true))

	for _, bot := range earlyCrashBots {
		if line, ok := r.botStrategy.PickChatLine(bot, ChatEventCrashEarly); ok {
			r.pushChat(bot.Name, line, true)
		}
	}

	return sleepWithContext(ctx, crashedPause)
}

// runWaitingCountdown : Broadcast countdown ticks during the WAITING phase.
func (r *Room) runWaitingCountdown(ctx context.Context) bool {
	endTime := time.Now().Add(waitingDuration)
	ticker := time.NewTicker(waitingTickRate)
	defer ticker.Stop()

	for {
		remaining := time.Until(endTime)
		if remaining <= 0 {
			return true
		}

		r.mu.Lock()
		r.countdownMs = remaining.Milliseconds()
		r.mu.Unlock()

		r.hub.Broadcast(tickEvent{
			Type:        "tick",
			Multiplier:  1.00,
			CountdownMs: remaining.Milliseconds(),
			ViewerCount: r.hub.ClientCount(),
		})

		select {
		case <-ticker.C:
		case <-ctx.Done():
			return false
		}
	}
}

// runFlyingLoop : Advance multiplier every 100ms and trigger bot auto-cashouts.
func (r *Room) runFlyingLoop(ctx context.Context, crashDuration time.Duration) bool {
	startedAt := time.Now()
	ticker := time.NewTicker(flyingTickRate)
	defer ticker.Stop()

	for {
		elapsed := time.Since(startedAt)
		if elapsed >= crashDuration {
			return true
		}

		mult := r.engine.ComputeMultiplierAt(elapsed)

		r.mu.Lock()
		r.multiplier = mult
		betsChanged := false
		var winningBots []BotPersonality

		for _, bet := range r.bets {
			if bet.IsBot && !bet.CashedOut && mult >= bet.autoCashoutMult {
				bet.CashedOut = true
				bet.CashoutMult = bet.autoCashoutMult
				bet.Payout = r.engine.CalculatePayout(bet.BetAmount, bet.autoCashoutMult)
				betsChanged = true
				if bet.botProfile != nil {
					winningBots = append(winningBots, *bet.botProfile)
				}
			}
		}
		var snapshotBets []PlayerBet
		if betsChanged {
			snapshotBets = r.sortedBetsLocked()
		}
		r.mu.Unlock()

		if betsChanged {
			r.hub.Broadcast(betsUpdateEvent{Type: "bets_update", Bets: snapshotBets})
			for _, bot := range winningBots {
				if line, ok := r.botStrategy.PickChatLine(bot, ChatEventWin); ok {
					r.pushChat(bot.Name, line, true)
				}
			}
		}

		r.hub.Broadcast(tickEvent{
			Type:        "tick",
			Multiplier:  mult,
			ViewerCount: r.hub.ClientCount(),
		})

		select {
		case <-ticker.C:
		case <-ctx.Done():
			return false
		}
	}
}

// spawnBots : Launch goroutines so AI bots stagger their bets naturally during WAITING.
func (r *Room) spawnBots(roundCtx context.Context, roundID string) {
	for _, bot := range r.botStrategy.Roster {
		decision := r.botStrategy.DecideBet(bot)
		if !decision.ShouldJoin {
			continue
		}

		botCopy := bot
		delayMs := rand.IntN(3500) + 200
		go func() {
			if !sleepWithContext(roundCtx, time.Duration(delayMs)*time.Millisecond) {
				return
			}

			r.mu.Lock()
			if r.phase != PhaseWaiting || r.roundID != roundID {
				r.mu.Unlock()
				return
			}
			key := "bot:" + botCopy.Name
			r.bets[key] = &PlayerBet{
				Username:        botCopy.Name,
				IsBot:           true,
				BetAmount:       decision.BetAmount,
				autoCashoutMult: decision.AutoCashoutMult,
				botProfile:      &botCopy,
			}
			snapshotBets := r.sortedBetsLocked()
			r.mu.Unlock()

			r.hub.Broadcast(betsUpdateEvent{Type: "bets_update", Bets: snapshotBets})
			if line, ok := r.botStrategy.PickChatLine(botCopy, ChatEventBet); ok {
				r.pushChat(botCopy.Name, line, true)
			}
		}()
	}
}

// PlaceBet : Validate phase, deduct coins via settlement ledger, and register a player bet.
func (r *Room) PlaceBet(ctx context.Context, userID, username string, amount int64) (*PlayerBet, int64, error) {
	if amount <= 0 {
		return nil, 0, core.ErrInvalidBetAmount
	}

	r.mu.Lock()
	if r.phase != PhaseWaiting {
		r.mu.Unlock()
		return nil, 0, ErrRoundNotWaiting
	}
	if _, exists := r.bets[userID]; exists || r.pendingBets[userID] {
		r.mu.Unlock()
		return nil, 0, ErrAlreadyBet
	}
	r.pendingBets[userID] = true
	roundID := r.roundID
	r.mu.Unlock()

	// Deduct coins outside the mutex lock to avoid blocking the game loop on DB I/O
	entry, err := r.settlement.PlaceBet(ctx, userID, gameName, roundID, amount)
	if err != nil {
		r.mu.Lock()
		delete(r.pendingBets, userID)
		r.mu.Unlock()
		return nil, 0, err
	}

	r.mu.Lock()
	delete(r.pendingBets, userID)
	if r.phase != PhaseWaiting || r.roundID != roundID {
		r.mu.Unlock()
		// Refund automatically if the round took off while the DB write finished
		refundEntry, refundErr := r.settlement.PayoutWin(context.Background(), userID, gameName, roundID, amount)
		if refundErr != nil {
			log.Printf("tothemoon refund failed for user %s: %v", userID, refundErr)
		}
		balance := entry.BalanceAfter
		if refundEntry != nil {
			balance = refundEntry.BalanceAfter
		}
		return nil, balance, ErrRoundNotWaiting
	}

	bet := &PlayerBet{
		UserID:    userID,
		Username:  username,
		IsBot:     false,
		BetAmount: amount,
	}
	r.bets[userID] = bet
	betCopy := *bet
	snapshotBets := r.sortedBetsLocked()
	r.mu.Unlock()

	r.hub.Broadcast(betsUpdateEvent{Type: "bets_update", Bets: snapshotBets})
	return &betCopy, entry.BalanceAfter, nil
}

// CashOut : Lock in the current multiplier for an active player bet and credit payout.
func (r *Room) CashOut(ctx context.Context, userID string) (*PlayerBet, int64, error) {
	r.mu.Lock()
	if r.phase != PhaseFlying {
		r.mu.Unlock()
		return nil, 0, ErrRoundNotFlying
	}
	bet, exists := r.bets[userID]
	if !exists {
		r.mu.Unlock()
		return nil, 0, ErrNoActiveBet
	}
	if bet.CashedOut {
		r.mu.Unlock()
		return nil, 0, ErrAlreadyCashedOut
	}

	mult := r.multiplier
	payout := r.engine.CalculatePayout(bet.BetAmount, mult)
	bet.CashedOut = true
	bet.CashoutMult = mult
	bet.Payout = payout
	roundID := r.roundID
	betCopy := *bet
	snapshotBets := r.sortedBetsLocked()
	r.mu.Unlock()

	entry, err := r.settlement.PayoutWin(ctx, userID, gameName, roundID, payout)
	if err != nil {
		log.Printf("tothemoon payout failed for user %s round %s: %v", userID, roundID, err)
		return nil, 0, err
	}

	r.hub.Broadcast(betsUpdateEvent{Type: "bets_update", Bets: snapshotBets})
	return &betCopy, entry.BalanceAfter, nil
}

// Snapshot : Return the current full room state for newly connected WebSocket clients.
func (r *Room) Snapshot() RoomSnapshot {
	r.mu.RLock()
	revealSeed := r.phase == PhaseCrashed
	r.mu.RUnlock()
	return r.buildSnapshotLockedOrSafe("snapshot", revealSeed)
}

func (r *Room) buildSnapshotLockedOrSafe(eventType string, revealSeed bool) RoomSnapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()

	historyCopy := make([]HistoryItem, len(r.history))
	copy(historyCopy, r.history)
	chatCopy := make([]ChatMessage, len(r.recentChat))
	copy(chatCopy, r.recentChat)

	snap := RoomSnapshot{
		Type:           eventType,
		RoundID:        r.roundID,
		Nonce:          r.nonce,
		Phase:          r.phase,
		Multiplier:     r.multiplier,
		CountdownMs:    r.countdownMs,
		ServerSeedHash: r.serverSeedHash,
		ViewerCount:    r.hub.ClientCount(),
		Bets:           r.sortedBetsLocked(),
		History:        historyCopy,
		RecentChat:     chatCopy,
	}
	if revealSeed {
		snap.CrashPoint = r.crashPoint
		snap.ServerSeed = r.serverSeed
	}
	return snap
}

func (r *Room) sortedBetsLocked() []PlayerBet {
	result := make([]PlayerBet, 0, len(r.bets))
	for _, bet := range r.bets {
		result = append(result, *bet)
	}
	slices.SortFunc(result, func(a, b PlayerBet) int {
		return cmp.Compare(b.BetAmount, a.BetAmount)
	})
	return result
}

func (r *Room) pushChat(username, message string, isBot bool) {
	msg := ChatMessage{
		Username:  username,
		Message:   message,
		IsBot:     isBot,
		Timestamp: time.Now().UnixMilli(),
	}

	r.mu.Lock()
	r.recentChat = append(r.recentChat, msg)
	if len(r.recentChat) > maxRecentChatItems {
		r.recentChat = r.recentChat[len(r.recentChat)-maxRecentChatItems:]
	}
	r.mu.Unlock()

	r.hub.Broadcast(chatEventPayload{Type: "chat", Message: msg})
}

func sleepWithContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}
