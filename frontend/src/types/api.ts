// User : Represent a player account returned by the Go backend.
export interface User {
    id: string
    username: string
    email: string
    balance: number
    is_bot: boolean
    created_at: string
    updated_at: string
}

// RoundPhase : Define the lifecycle state of a To The Moon round.
export type RoundPhase = 'WAITING' | 'FLYING' | 'CRASHED'

// PlayerBet : Represent a bet entry displayed inside the live round table.
export interface PlayerBet {
    username: string
    is_bot: boolean
    bet_amount: number
    cashed_out: boolean
    cashout_mult?: number
    payout?: number
}

// HistoryItem : Store past round crash multiplier and provably fair proof.
export interface HistoryItem {
    round_id: string
    crash_point: number
    server_seed: string
    seed_hash: string
}

// ChatMessage : Represent a parody chat message inside To The Moon.
export interface ChatMessage {
    username: string
    message: string
    is_bot: boolean
    timestamp: number
}

// RoomSnapshot : Match the Go RoomSnapshot JSON payload.
export interface RoomSnapshot {
    type: 'snapshot' | 'phase_change'
    round_id: string
    nonce: number
    phase: RoundPhase
    multiplier: number
    crash_point?: number
    countdown_ms: number
    server_seed_hash: string
    server_seed?: string
    viewer_count: number
    bets: PlayerBet[]
    history: HistoryItem[]
    recent_chat: ChatMessage[]
}

// WsEvent : Represent all typed events pushed over /ws/tothemoon.
export type WsEvent =
    | RoomSnapshot
    | {
    type: 'tick'
    multiplier: number
    countdown_ms?: number
    viewer_count: number
}
    | {
    type: 'bets_update'
    bets: PlayerBet[]
}
    | {
    type: 'chat'
    message: ChatMessage
}