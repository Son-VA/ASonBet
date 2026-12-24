package tothemoon

import (
	"math/rand/v2"
)

// ChatEvent : Define the trigger event for bot parody chat messages.
type ChatEvent string

const (
	ChatEventBet        ChatEvent = "BET"
	ChatEventWin        ChatEvent = "WIN"
	ChatEventCrashEarly ChatEvent = "CRASH_EARLY"
)

// BotPersonality : Define the risk profile and betting behavior of a simulated bot.
type BotPersonality struct {
	Name          string  `json:"name"`
	JoinChance    float64 `json:"-"`
	MinBet        int64   `json:"-"`
	MaxBet        int64   `json:"-"`
	MinTargetMult float64 `json:"-"`
	MaxTargetMult float64 `json:"-"`
	ChatChance    float64 `json:"-"`
}

// BotDecision : Represent a bot's betting action for a single round.
type BotDecision struct {
	ShouldJoin      bool
	BotName         string
	BetAmount       int64
	AutoCashoutMult float64
}

// BotStrategy : Generate betting decisions and parody chat lines for AI bots.
type BotStrategy struct {
	Roster []BotPersonality
}

// NewDefaultBotStrategy : Create a BotStrategy preloaded with varied parody personalities.
func NewDefaultBotStrategy() *BotStrategy {
	return &BotStrategy{
		Roster: []BotPersonality{
			{
				Name:          "AnNonChoBen",
				JoinChance:    0.85,
				MinBet:        100,
				MaxBet:        500,
				MinTargetMult: 1.15,
				MaxTargetMult: 1.50,
				ChatChance:    0.25,
			},
			{
				Name:          "CanBangTaiChinh",
				JoinChance:    0.70,
				MinBet:        300,
				MaxBet:        1500,
				MinTargetMult: 1.60,
				MaxTargetMult: 3.00,
				ChatChance:    0.20,
			},
			{
				Name:          "SaoHoaKhongXa",
				JoinChance:    0.55,
				MinBet:        500,
				MaxBet:        3000,
				MinTargetMult: 3.50,
				MaxTargetMult: 12.00,
				ChatChance:    0.30,
			},
			{
				Name:          "BinhTinhAllIn",
				JoinChance:    0.40,
				MinBet:        1000,
				MaxBet:        5000,
				MinTargetMult: 2.00,
				MaxTargetMult: 6.00,
				ChatChance:    0.35,
			},
		},
	}
}

// DecideBet : Choose whether a bot joins the round and determine its bet and cashout target.
func (s *BotStrategy) DecideBet(bot BotPersonality) BotDecision {
	if rand.Float64() > bot.JoinChance {
		return BotDecision{ShouldJoin: false, BotName: bot.Name}
	}

	// Pick a random bet amount rounded down to the nearest 50 coins for realism
	betRange := bot.MaxBet - bot.MinBet
	rawBet := bot.MinBet
	if betRange > 0 {
		rawBet += rand.Int64N(betRange + 1)
	}
	betAmount := (rawBet / 50) * 50
	if betAmount <= 0 {
		betAmount = bot.MinBet
	}

	// Pick a random auto-cashout target multiplier rounded to 2 decimal places
	multSpan := bot.MaxTargetMult - bot.MinTargetMult
	targetMult := bot.MinTargetMult + rand.Float64()*multSpan
	targetMult = float64(int64(targetMult*100)) / 100

	return BotDecision{
		ShouldJoin:      true,
		BotName:         bot.Name,
		BetAmount:       betAmount,
		AutoCashoutMult: targetMult,
	}
}

// PickChatLine : Return a random parody chat message matching a game event if triggered.
func (s *BotStrategy) PickChatLine(bot BotPersonality, event ChatEvent) (string, bool) {
	if rand.Float64() > bot.ChatChance {
		return "", false
	}

	lines := map[ChatEvent][]string{
		ChatEventBet: {
			"Ván này lên mặt trăng anh em ơi",
			"Cược nhẹ lấy cảm giác thôi",
			"Vào lệnh rồi, đừng nổ sớm nhé",
		},
		ChatEventWin: {
			"Ăn non thế này ngủ mới ngon",
			"Chốt lời kịp lúc, quá đẹp",
			"Nhẹ nhàng kiếm thêm ít xu ảo",
		},
		ChatEventCrashEarly: {
			"Vừa cất cánh đã gãy cánh rồi",
			"Ảo thật đấy, lại phải bấm cứu trợ",
			"Thôi tắt app đi ngủ",
		},
	}

	pool, exists := lines[event]
	if !exists || len(pool) == 0 {
		return "", false
	}

	return pool[rand.IntN(len(pool))], true
}
