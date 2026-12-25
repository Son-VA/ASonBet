import { useEffect, useState } from 'react'
import { apiFetch } from './api/client'
import { AuthModal } from './components/AuthModal'
import { TermsModal } from './components/TermsModal'
import { TrollDepositModal } from './components/TrollDepositModal'
import { ToTheMoonPage } from './features/tothemoon/ToTheMoonPage'
import type { User } from './types/api'

const TOKEN_STORAGE_KEY = 'asonbet_token'

// App : Render the ASonBet parody layout, disclaimer banner, wallet controls, and active game.
export default function App() {
  const [token, setToken] = useState<string | null>(() =>
      localStorage.getItem(TOKEN_STORAGE_KEY),
  )
  const [user, setUser] = useState<User | null>(null)
  const [authOpen, setAuthOpen] = useState(false)
  const [trollOpen, setTrollOpen] = useState(false)
  const [termsOpen, setTermsOpen] = useState(false)
  const [toast, setToast] = useState('')

  useEffect(() => {
    if (!token) {
      setUser(null)
      return
    }
    apiFetch<{ user: User }>('/api/auth/me', {}, token)
        .then((res) => setUser(res.user))
        .catch(() => {
          localStorage.removeItem(TOKEN_STORAGE_KEY)
          setToken(null)
          setUser(null)
        })
  }, [token])

  const showToast = (msg: string) => {
    setToast(msg)
    window.setTimeout(() => setToast(''), 3500)
  }

  const handleAuthenticated = (loggedInUser: User, newToken: string) => {
    localStorage.setItem(TOKEN_STORAGE_KEY, newToken)
    setToken(newToken)
    setUser(loggedInUser)
    showToast(`Chào mừng ${loggedInUser.username}!`)
  }

  const handleLogout = () => {
    localStorage.removeItem(TOKEN_STORAGE_KEY)
    setToken(null)
    setUser(null)
  }

  const handleClaimFaucet = async () => {
    if (!token || !user) {
      setAuthOpen(true)
      return
    }
    try {
      const res = await apiFetch<{ ledger_entry: { balance_after: number } }>(
          '/api/wallet/faucet',
          { method: 'POST' },
          token,
      )
      setUser((prev) =>
          prev ? { ...prev, balance: res.ledger_entry.balance_after } : prev,
      )
      showToast('Nhận thành công +5,000 xu cứu trợ khởi nghiệp!')
    } catch (err) {
      showToast(
          err instanceof Error ? err.message : 'Chưa đủ điều kiện nhận cứu trợ',
      )
    }
  }

  return (
      <div className="flex min-h-screen flex-col">
        {/* Parody & Legal Safety Disclaimer Banner */}
        <div className="bg-amber-500/15 px-4 py-1.5 text-center text-xs font-medium text-amber-200">
          <strong>ASonBet (Parody / Học lập trình):</strong> 100% miễn phí &amp;
          xu ảo. Không nạp tiền thật, không đổi thưởng, không giá trị quy đổi.
        </div>

        {/* Header Navigation */}
        <header className="border-b border-slate-800 bg-slate-900/90 backdrop-blur">
          <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-3">
            <div className="flex items-center gap-3">
            <span className="text-2xl font-black tracking-tight text-white">
              ASon<span className="text-emerald-400">Bet</span>
            </span>
              <span className="rounded bg-slate-800 px-2 py-0.5 text-[11px] font-semibold text-sky-300">
              To The Moon
            </span>
            </div>

            <div className="flex flex-wrap items-center gap-2">
              {/* Prominent Parody Deposit Button */}
              <button
                  onClick={() => setTrollOpen(true)}
                  className="rounded-lg bg-gradient-to-r from-amber-400 to-orange-500 px-3.5 py-2 text-xs font-black uppercase tracking-wide text-slate-950 shadow-md transition hover:brightness-110"
              >
                NẠP TIỀN
              </button>

              {user ? (
                  <>
                    <div className="flex items-center gap-2 rounded-lg border border-slate-700 bg-slate-800 px-3 py-1.5 text-sm">
                  <span className="font-bold text-amber-300">
                    {user.balance.toLocaleString()} xu
                  </span>
                      <button
                          onClick={handleClaimFaucet}
                          className="rounded bg-emerald-500/20 px-2 py-0.5 text-xs font-semibold text-emerald-300 hover:bg-emerald-500/30"
                      >
                        +Cứu trợ
                      </button>
                    </div>
                    <span className="text-sm font-medium text-slate-300">
                  {user.username}
                </span>
                    <button
                        onClick={handleLogout}
                        className="rounded-lg bg-slate-800 px-3 py-2 text-xs font-semibold text-slate-300 hover:bg-slate-700"
                    >
                      Thoát
                    </button>
                  </>
              ) : (
                  <button
                      onClick={() => setAuthOpen(true)}
                      className="rounded-lg bg-emerald-500 px-4 py-2 text-sm font-bold text-slate-950 hover:bg-emerald-400"
                  >
                    Đăng nhập / Đăng ký
                  </button>
              )}
            </div>
          </div>
        </header>

        {/* Main Content */}
        <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-6">
          {toast && (
              <div className="mb-4 rounded-xl border border-sky-500/30 bg-sky-500/15 px-4 py-2 text-sm text-sky-200">
                {toast}
              </div>
          )}
          <ToTheMoonPage
              user={user}
              token={token}
              onBalanceChange={(newBalance) =>
                  setUser((prev) => (prev ? { ...prev, balance: newBalance } : prev))
              }
              onRequireLogin={() => setAuthOpen(true)}
          />
        </main>

        {/* Footer */}
        <footer className="border-t border-slate-800 bg-slate-900/60 px-4 py-4 text-center text-xs text-slate-400">
          ASonBet — Dự án mô phỏng phi thương mại &amp; học kỹ thuật phần mềm ·{' '}
          <button
              onClick={() => setTermsOpen(true)}
              className="font-semibold text-sky-400 hover:underline"
          >
            Điều khoản &amp; Miễn trừ trách nhiệm
          </button>
        </footer>

        <AuthModal
            isOpen={authOpen}
            onClose={() => setAuthOpen(false)}
            onAuthenticated={handleAuthenticated}
        />
        <TrollDepositModal
            isOpen={trollOpen}
            onClose={() => setTrollOpen(false)}
            onGoFaucet={handleClaimFaucet}
        />
        <TermsModal isOpen={termsOpen} onClose={() => setTermsOpen(false)} />
      </div>
  )
}