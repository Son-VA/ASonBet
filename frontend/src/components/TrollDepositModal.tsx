interface TrollDepositModalProps {
    isOpen: boolean
    onClose: () => void
    onGoFaucet: () => void
}

// TrollDepositModal : Reveal the parody no-deposit policy and optional pure author donation info.
export function TrollDepositModal({
                                      isOpen,
                                      onClose,
                                      onGoFaucet,
                                  }: TrollDepositModalProps) {
    if (!isOpen) return null

    return (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4">
            <div className="w-full max-w-lg rounded-2xl border border-amber-500/50 bg-slate-900 p-6 shadow-2xl">
                <div className="mb-3 flex items-center justify-between">
          <span className="rounded-full bg-amber-500/20 px-3 py-1 text-xs font-bold uppercase tracking-wider text-amber-300">
            Cổng Nạp Tiền Parody
          </span>
                    <button
                        onClick={onClose}
                        className="rounded-lg px-2 py-1 text-slate-400 hover:bg-slate-800 hover:text-white"
                    >
                        ✕
                    </button>
                </div>

                <h2 className="mb-2 text-2xl font-extrabold text-white">
                    Bị lừa rồi! Làm gì có nạp tiền thật
                </h2>
                <p className="mb-4 text-sm leading-relaxed text-slate-300">
                    ASonBet là website <strong>mô phỏng 100% miễn phí</strong> phục vụ học
                    lập trình. Bạn <strong>không thể nạp tiền thật</strong> để mua xu và
                    cũng <strong>không thể rút tiền/đổi thưởng</strong> dưới mọi hình thức.
                    Hết xu thì bấm nhận trợ cấp miễn phí thôi!
                </p>

                <button
                    onClick={() => {
                        onClose()
                        onGoFaucet()
                    }}
                    className="mb-5 w-full rounded-xl bg-emerald-500 py-2.5 font-bold text-slate-950 hover:bg-emerald-400"
                >
                    Nhận xu cứu trợ miễn phí (Faucet)
                </button>

                <div className="rounded-xl border border-slate-700 bg-slate-800/60 p-4">
                    <p className="mb-1 text-sm font-semibold text-sky-300">
                        Donate ủng hộ tác giả (Hoàn toàn tự nguyện)
                    </p>
                    <p className="text-xs leading-relaxed text-slate-400">
                        Nếu thấy web vui và muốn mời tác giả ly cà phê duy trì server học
                        tập, bạn có thể gắn link Buy Me a Coffee / QR cá nhân tại đây.{' '}
                        <strong className="text-slate-200">
                            Lưu ý pháp lý: Donate không liên kết tài khoản, không cộng xu,
                            không VIP và không tạo bất kỳ quyền lợi nào trong game.
                        </strong>
                    </p>
                </div>
            </div>
        </div>
    )
}