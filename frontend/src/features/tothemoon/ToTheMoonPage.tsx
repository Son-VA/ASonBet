import { useEffect, useMemo, useRef, useState } from 'react'
import { apiFetch, WS_BASE_URL } from '../../api/client'
import type {
    ChatMessage,
    HistoryItem,
    PlayerBet,
    RoundPhase,
    User,
    WsEvent,
} from '../../types/api'

interface ToTheMoonPageProps {
    user: User | null
    token: string | null
    onBalanceChange: (newBalance: number) => void
    onRequireLogin: () => void
}

// ToTheMoonPage : Render the real-time rocket multiplier game connected via WebSocket.
export function ToTheMoonPage({
                                  user,
                                  token,
                                  onBalanceChange,
                                  onRequireLogin,
                              }: ToTheMoonPageProps) {
    const [phase, setPhase] = useState<RoundPhase>('WAITING')
    const [multiplier, setMultiplier] = useState(1.0)
    const [countdownMs, setCountdownMs] = useState(5000)
    const [seedHash, setSeedHash] = useState('')
    const [revealedSeed, setRevealedSeed] = useState('')
    const [viewerCount, setViewerCount] = useState(0)
    const [bets, setBets] = useState<PlayerBet[]>([])
    const [history, setHistory] = useState<HistoryItem[]>([])
    const [chat, setChat] = useState<ChatMessage[]>([])
    const [connected, setConnected] = useState(false)
    const [betAmount, setBetAmount] = useState('500')
    const [statusMsg, setStatusMsg] = useState('')
    const [selectedProof, setSelectedProof] = useState<HistoryItem | null>(null)
    const chatEndRef = useRef<HTMLDivElement>(null)

    useEffect(() => {
        let socket: WebSocket | null = null
        let reconnectTimer: number | undefined
        let unmounted = false

        const connect = () => {
            socket = new WebSocket(`${WS_BASE_URL}/ws/tothemoon`)
            socket.onopen = () => setConnected(true)
            socket.onclose = () => {
                setConnected(false)
                if (!unmounted) {
                    reconnectTimer = window.setTimeout(connect, 2000)
                }
            }
            socket.onmessage = (e) => {
                const event: WsEvent = JSON.parse(e.data)
                if (event.type === 'snapshot' || event.type === 'phase_change') {
                    setPhase(event.phase)
                    setMultiplier(event.multiplier)
                    setCountdownMs(event.countdown_ms)
                    setSeedHash(event.server_seed_hash)
                    setRevealedSeed(event.server_seed ?? '')
                    setViewerCount(event.viewer_count)
                    setBets(event.bets ?? [])
                    setHistory(event.history ?? [])
                    if (event.type === 'snapshot') {
                        setChat(event.recent_chat ?? [])
                    }
                    if (event.phase === 'WAITING') {
                        setStatusMsg('')
                    }
                } else if (event.type === 'tick') {
                    setMultiplier(event.multiplier)
                    if (event.countdown_ms !== undefined) {
                        setCountdownMs(event.countdown_ms)
                    }
                    setViewerCount(event.viewer_count)
                } else if (event.type === 'bets_update') {
                    setBets(event.bets ?? [])
                } else if (event.type === 'chat') {
                    setChat((prev) => [...prev.slice(-24), event.message])
                }
            }
        }

        connect()
        return () => {
            unmounted = true
            if (reconnectTimer) window.clearTimeout(reconnectTimer)
            socket?.close()
        }
    }, [])

    useEffect(() => {
        chatEndRef.current?.scrollIntoView({ behavior: 'smooth' })
    }, [chat])

    const myBet = useMemo(
        () =>
            user
                ? bets.find((b) => !b.is_bot && b.username === user.username)
                : undefined,
        [bets, user],
    )

    const handlePlaceBet = async () => {
        if (!token || !user) {
            onRequireLogin()
            return
        }
        const parsedAmount = Number(betAmount)
        if (!Number.isInteger(parsedAmount) || parsedAmount <= 0) {
            setStatusMsg('Số xu cược phải là số nguyên dương')
            return
        }
        try {
            const res = await apiFetch<{ bet: PlayerBet; balance_after: number }>(
                '/api/games/tothemoon/bet',
                { method: 'POST', body: JSON.stringify({ amount: parsedAmount }) },
                token,
            )
            onBalanceChange(res.balance_after)
            setStatusMsg(`Đã đặt ${res.bet.bet_amount.toLocaleString()} xu ảo!`)
        } catch (err) {
            setStatusMsg(err instanceof Error ? err.message : 'Đặt cược thất bại')
        }
    }

    const handleCashOut = async () => {
        if (!token) return
        try {
            const res = await apiFetch<{ bet: PlayerBet; balance_after: number }>(
                '/api/games/tothemoon/cashout',
                { method: 'POST' },
                token,
            )
            onBalanceChange(res.balance_after)
            setStatusMsg(
                `Chốt lời tại ${res.bet.cashout_mult?.toFixed(2)}x (+${res.bet.payout?.toLocaleString()} xu)!`,
            )
        } catch (err) {
            setStatusMsg(err instanceof Error ? err.message : 'Chốt lời thất bại')
        }
    }

    // Compute SVG rocket curve coordinates scaled to current multiplier
    const progress = Math.min(1, Math.log(Math.max(1, multiplier)) / Math.log(10))
    const endX = 40 + progress * 510
    const endY = 225 - Math.pow(progress, 1.35) * 185
    const curveColor =
        phase === 'CRASHED' ? '#f43f5e' : phase === 'FLYING' ? '#34d399' : '#38bdf8'

    return (
        <div className="grid gap-5 lg:grid-cols-12">
            {/* Main Rocket Stage + Controls */}
            <div className="space-y-4 lg:col-span-8">
                {/* History Bar */}
                <div className="flex flex-wrap items-center gap-2 rounded-xl border border-slate-800 bg-slate-900/70 p-3">
          <span className="mr-1 text-xs font-semibold uppercase text-slate-400">
            Lịch sử:
          </span>
                    {history.length === 0 ? (
                        <span className="text-xs text-slate-500">
              Đang chờ ván đầu tiên nổ...
            </span>
                    ) : (
                        history.map((item) => (
                            <button
                                key={item.round_id}
                                onClick={() => setSelectedProof(item)}
                                className={`rounded-md px-2.5 py-1 text-xs font-bold transition hover:scale-105 ${
                                    item.crash_point >= 2
                                        ? 'bg-emerald-500/20 text-emerald-300'
                                        : item.crash_point <= 1.2
                                            ? 'bg-rose-500/20 text-rose-300'
                                            : 'bg-slate-700 text-slate-200'
                                }`}
                            >
                                {item.crash_point.toFixed(2)}x
                            </button>
                        ))
                    )}
                </div>

                {/* Provably Fair Proof Inspector */}
                {selectedProof && (
                    <div className="rounded-xl border border-sky-500/30 bg-slate-900 p-3 text-xs text-slate-300">
                        <div className="mb-1 flex items-center justify-between">
                            <strong className="text-sky-300">
                                Kiểm chứng Provably Fair ({selectedProof.crash_point.toFixed(2)}
                                x)
                            </strong>
                            <button
                                onClick={() => setSelectedProof(null)}
                                className="text-slate-400 hover:text-white"
                            >
                                Đóng
                            </button>
                        </div>
                        <p className="break-all">
                            <span className="text-slate-500">Seed Hash: </span>
                            {selectedProof.seed_hash}
                        </p>
                        <p className="break-all">
                            <span className="text-slate-500">Server Seed: </span>
                            {selectedProof.server_seed}
                        </p>
                    </div>
                )}

                {/* Live Chart Canvas */}
                <div className="relative overflow-hidden rounded-2xl border border-slate-800 bg-slate-950 p-4">
                    <div className="mb-2 flex items-center justify-between text-xs text-slate-400">
            <span>
              Trạng thái:{' '}
                <strong className={connected ? 'text-emerald-400' : 'text-rose-400'}>
                {connected ? 'Live WS' : 'Đang kết nối lại...'}
              </strong>
            </span>
                        <span>Đang xem: {viewerCount}</span>
                    </div>

                    <svg viewBox="0 0 600 260" className="h-64 w-full">
                        <line x1="40" y1="225" x2="570" y2="225" stroke="#1e293b" strokeWidth="2" />
                        <line x1="40" y1="25" x2="40" y2="225" stroke="#1e293b" strokeWidth="2" />
                        {phase !== 'WAITING' && (
                            <>
                                <path
                                    d={`M 40 225 Q ${(40 + endX) / 2} 225 ${endX} ${endY}`}
                                    fill="none"
                                    stroke={curveColor}
                                    strokeWidth="4"
                                    strokeLinecap="round"
                                />
                                <circle cx={endX} cy={endY} r="7" fill={curveColor} />
                                <text x={endX - 10} y={endY - 14} fontSize="22">
                                    {phase === 'CRASHED' ? '💥' : '🚀'}
                                </text>
                            </>
                        )}
                    </svg>

                    <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center">
                        {phase === 'WAITING' ? (
                            <>
                <span className="text-sm font-semibold uppercase tracking-widest text-sky-400">
                  Chuẩn bị phóng
                </span>
                                <span className="text-5xl font-black text-white">
                  {(countdownMs / 1000).toFixed(1)}s
                </span>
                            </>
                        ) : (
                            <>
                <span
                    className={`text-6xl font-black tracking-tight ${
                        phase === 'CRASHED' ? 'text-rose-500' : 'text-emerald-400'
                    }`}
                >
                  {multiplier.toFixed(2)}x
                </span>
                                {phase === 'CRASHED' && (
                                    <span className="mt-1 text-sm font-bold uppercase text-rose-400">
                    ĐÃ NỔ!
                  </span>
                                )}
                            </>
                        )}
                    </div>

                    <p className="mt-2 truncate text-[11px] text-slate-500">
                        Hash ván hiện tại: {seedHash || '...'}
                        {revealedSeed ? ` | Seed mở khóa: ${revealedSeed}` : ''}
                    </p>
                </div>

                {/* Bet Control Bar */}
                <div className="rounded-2xl border border-slate-800 bg-slate-900 p-4">
                    <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
                        <div className="flex flex-1 flex-col gap-2">
                            <div className="flex items-center gap-2">
                                <input
                                    type="number"
                                    min={1}
                                    value={betAmount}
                                    onChange={(e) => setBetAmount(e.target.value)}
                                    className="w-full rounded-lg border border-slate-700 bg-slate-800 px-3 py-2 text-lg font-bold text-white focus:border-emerald-400 focus:outline-none"
                                />
                                {[100, 500, 1000].map((val) => (
                                    <button
                                        key={val}
                                        onClick={() => setBetAmount(String(val))}
                                        className="rounded-lg bg-slate-800 px-3 py-2 text-xs font-semibold text-slate-300 hover:bg-slate-700"
                                    >
                                        {val}
                                    </button>
                                ))}
                                {user && (
                                    <button
                                        onClick={() => setBetAmount(String(user.balance))}
                                        className="rounded-lg bg-slate-800 px-3 py-2 text-xs font-semibold text-amber-300 hover:bg-slate-700"
                                    >
                                        ALL
                                    </button>
                                )}
                            </div>
                            {statusMsg && (
                                <p className="text-xs text-sky-300">{statusMsg}</p>
                            )}
                        </div>

                        {phase === 'FLYING' && myBet && !myBet.cashed_out ? (
                            <button
                                onClick={handleCashOut}
                                className="min-w-44 rounded-xl bg-amber-400 px-6 py-3.5 text-lg font-black text-slate-950 shadow-lg hover:bg-amber-300"
                            >
                                CHỐT LỜI ({multiplier.toFixed(2)}x)
                            </button>
                        ) : (
                            <button
                                onClick={handlePlaceBet}
                                disabled={phase !== 'WAITING' || Boolean(myBet)}
                                className="min-w-44 rounded-xl bg-emerald-500 px-6 py-3.5 text-lg font-black text-slate-950 hover:bg-emerald-400 disabled:cursor-not-allowed disabled:bg-slate-700 disabled:text-slate-400"
                            >
                                {myBet
                                    ? myBet.cashed_out
                                        ? `Đã ăn ${myBet.cashout_mult?.toFixed(2)}x`
                                        : 'Đã vào lệnh'
                                    : 'ĐẶT CƯỢC'}
                            </button>
                        )}
                    </div>
                </div>
            </div>

            {/* Right Column: Live Bets Table + Parody Chat */}
            <div className="flex flex-col gap-4 lg:col-span-4">
                <div className="rounded-2xl border border-slate-800 bg-slate-900 p-4">
                    <h3 className="mb-3 text-sm font-bold uppercase tracking-wide text-slate-300">
                        Người chơi &amp; Bot ({bets.length})
                    </h3>
                    <div className="max-h-56 space-y-1.5 overflow-y-auto pr-1 text-xs">
                        {bets.length === 0 ? (
                            <p className="text-slate-500">Chưa có ai vào lệnh...</p>
                        ) : (
                            bets.map((b) => (
                                <div
                                    key={`${b.is_bot ? 'bot' : 'user'}-${b.username}`}
                                    className={`flex items-center justify-between rounded-lg px-2.5 py-2 ${
                                        b.cashed_out
                                            ? 'bg-emerald-500/10 text-emerald-200'
                                            : 'bg-slate-800/70 text-slate-200'
                                    }`}
                                >
                                    <div className="flex items-center gap-1.5">
                                        <span className="font-semibold">{b.username}</span>
                                        {b.is_bot && (
                                            <span className="rounded bg-sky-500/20 px-1.5 py-0.5 text-[10px] font-bold text-sky-300">
                        BOT
                      </span>
                                        )}
                                    </div>
                                    <div className="text-right">
                    <span className="font-mono">
                      {b.bet_amount.toLocaleString()}
                    </span>
                                        {b.cashed_out && (
                                            <span className="ml-2 font-bold text-emerald-400">
                        {b.cashout_mult?.toFixed(2)}x
                      </span>
                                        )}
                                    </div>
                                </div>
                            ))
                        )}
                    </div>
                </div>

                <div className="flex flex-1 flex-col rounded-2xl border border-slate-800 bg-slate-900 p-4">
                    <h3 className="mb-3 text-sm font-bold uppercase tracking-wide text-slate-300">
                        Phòng chat cà khịa
                    </h3>
                    <div className="h-52 space-y-2 overflow-y-auto pr-1 text-xs">
                        {chat.length === 0 ? (
                            <p className="text-slate-500">Bot đang rình mò...</p>
                        ) : (
                            chat.map((c, idx) => (
                                <div key={`${c.timestamp}-${idx}`} className="rounded-lg bg-slate-800/60 px-2.5 py-1.5">
                                    <span className="font-bold text-amber-300">{c.username}</span>
                                    {c.is_bot && (
                                        <span className="ml-1 text-[10px] text-sky-400">[BOT]</span>
                                    )}
                                    <span className="text-slate-300">: {c.message}</span>
                                </div>
                            ))
                        )}
                        <div ref={chatEndRef} />
                    </div>
                </div>
            </div>
        </div>
    )
}