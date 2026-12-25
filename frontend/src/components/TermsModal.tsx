interface TermsModalProps {
    isOpen: boolean
    onClose: () => void
}

// TermsModal : Explain the harmless educational and parody nature of ASonBet.
export function TermsModal({ isOpen, onClose }: TermsModalProps) {
    if (!isOpen) return null

    return (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4">
            <div className="w-full max-w-lg rounded-2xl border border-slate-700 bg-slate-900 p-6 shadow-2xl">
                <div className="mb-3 flex items-center justify-between">
                    <h2 className="text-xl font-bold text-white">
                        Điều khoản &amp; Miễn trừ trách nhiệm
                    </h2>
                    <button
                        onClick={onClose}
                        className="rounded-lg px-2 py-1 text-slate-400 hover:bg-slate-800 hover:text-white"
                    >
                        ✕
                    </button>
                </div>

                <ul className="space-y-2 text-sm leading-relaxed text-slate-300">
                    <li>
                        1. <strong>Mục đích học tập:</strong> ASonBet là dự án cá nhân nhằm
                        thực hành Go, WebSockets, PostgreSQL, Redis, React/TypeScript và CI/CD.
                    </li>
                    <li>
                        2. <strong>100% phi thương mại &amp; tiền ảo:</strong> Mọi đơn vị xu
                        trong web hoàn toàn vô giá trị ngoài đời thực, không nạp tiền thật,
                        không rút thưởng, không chuyển xu giữa người chơi (P2P).
                    </li>
                    <li>
                        3. <strong>Nút "Nạp Tiền" là tính năng Parody:</strong> Bấm vào sẽ
                        mở thông báo giải trí và nhắc lại bản chất miễn phí của trang web.
                    </li>
                    <li>
                        4. <strong>Donate độc lập:</strong> Mọi đóng góp tự nguyện (nếu có)
                        chỉ để ủng hộ tác giả cá nhân và không mang lại bất kỳ xu hay lợi
                        ích nào trong hệ thống.
                    </li>
                </ul>

                <button
                    onClick={onClose}
                    className="mt-5 w-full rounded-lg bg-slate-800 py-2 font-semibold text-white hover:bg-slate-700"
                >
                    Đã hiểu
                </button>
            </div>
        </div>
    )
}