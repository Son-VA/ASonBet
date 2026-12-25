import { useState, type FormEvent } from 'react'
import { apiFetch } from '../api/client'
import type { User } from '../types/api'

interface AuthModalProps {
    isOpen: boolean
    onClose: () => void
    onAuthenticated: (user: User, token: string) => void
}

// AuthModal : Display login and registration forms connected to /api/auth.
export function AuthModal({ isOpen, onClose, onAuthenticated }: AuthModalProps) {
    const [mode, setMode] = useState<'login' | 'register'>('login')
    const [username, setUsername] = useState('')
    const [email, setEmail] = useState('')
    const [password, setPassword] = useState('')
    const [error, setError] = useState('')
    const [loading, setLoading] = useState(false)

    if (!isOpen) return null

    const handleSubmit = async (e: FormEvent) => {
        e.preventDefault()
        setError('')
        setLoading(true)
        try {
            if (mode === 'register') {
                await apiFetch<{ user: User }>('/api/auth/register', {
                    method: 'POST',
                    body: JSON.stringify({ username, email, password }),
                })
            }
            const loginData = await apiFetch<{ token: string; user: User }>(
                '/api/auth/login',
                {
                    method: 'POST',
                    body: JSON.stringify({ username, password }),
                },
            )
            onAuthenticated(loginData.user, loginData.token)
            onClose()
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Có lỗi xảy ra')
        } finally {
            setLoading(false)
        }
    }

    return (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4">
            <div className="w-full max-w-md rounded-2xl border border-slate-700 bg-slate-900 p-6 shadow-2xl">
                <div className="mb-4 flex items-center justify-between">
                    <h2 className="text-xl font-bold text-white">
                        {mode === 'login' ? 'Đăng nhập ASonBet' : 'Đăng ký (+10,000 xu ảo)'}
                    </h2>
                    <button
                        onClick={onClose}
                        className="rounded-lg px-2 py-1 text-slate-400 hover:bg-slate-800 hover:text-white"
                    >
                        ✕
                    </button>
                </div>

                <form onSubmit={handleSubmit} className="space-y-3">
                    <input
                        type="text"
                        placeholder="Tên đăng nhập (>= 3 ký tự)"
                        value={username}
                        onChange={(e) => setUsername(e.target.value)}
                        required
                        className="w-full rounded-lg border border-slate-700 bg-slate-800 px-3 py-2 text-white focus:border-emerald-400 focus:outline-none"
                    />
                    {mode === 'register' && (
                        <input
                            type="email"
                            placeholder="Email (dùng để mô phỏng)"
                            value={email}
                            onChange={(e) => setEmail(e.target.value)}
                            required
                            className="w-full rounded-lg border border-slate-700 bg-slate-800 px-3 py-2 text-white focus:border-emerald-400 focus:outline-none"
                        />
                    )}
                    <input
                        type="password"
                        placeholder="Mật khẩu (>= 6 ký tự)"
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        required
                        className="w-full rounded-lg border border-slate-700 bg-slate-800 px-3 py-2 text-white focus:border-emerald-400 focus:outline-none"
                    />
                    {error && (
                        <p className="rounded-lg bg-rose-500/15 px-3 py-2 text-sm text-rose-300">
                            {error}
                        </p>
                    )}
                    <button
                        type="submit"
                        disabled={loading}
                        className="w-full rounded-lg bg-emerald-500 py-2.5 font-semibold text-slate-950 hover:bg-emerald-400 disabled:opacity-50"
                    >
                        {loading
                            ? 'Đang xử lý...'
                            : mode === 'login'
                                ? 'Đăng nhập'
                                : 'Tạo tài khoản miễn phí'}
                    </button>
                </form>

                <p className="mt-4 text-center text-sm text-slate-400">
                    {mode === 'login' ? 'Chưa có tài khoản?' : 'Đã có tài khoản?'}{' '}
                    <button
                        onClick={() => {
                            setMode(mode === 'login' ? 'register' : 'login')
                            setError('')
                        }}
                        className="font-semibold text-emerald-400 hover:underline"
                    >
                        {mode === 'login' ? 'Đăng ký ngay' : 'Đăng nhập'}
                    </button>
                </p>
            </div>
        </div>
    )
}