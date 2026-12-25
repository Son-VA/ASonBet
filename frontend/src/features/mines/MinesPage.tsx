// MinesPage : Placeholder layout for the multi-mode Mines UI built in Step 8B.
export function MinesPage() {
    return (
        <div className="mx-auto grid max-w-5xl grid-cols-1 gap-4 lg:grid-cols-[320px_1fr]">
            <section className="rounded-lg border border-slate-800 bg-slate-900 p-4">
                <h1 className="text-lg font-semibold text-white">Mines</h1>
                <p className="mt-2 text-sm text-slate-400">
                    Bảng đặt cược và chọn chế độ lưới (3x3 - 8x8) sẽ gắn ở Bước 8B.
                </p>
            </section>
            <section className="flex min-h-80 items-center justify-center rounded-lg border border-dashed border-slate-700 bg-slate-900/50 p-4 text-sm text-slate-400">
                Khu vực bàn cờ Mines
            </section>
        </div>
    );
}