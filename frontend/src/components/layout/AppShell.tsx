import { useState } from "react";
import { Link, NavLink, Outlet } from "react-router";
import { useAuth } from "../../features/auth/AuthContext";

const navLinkClass = ({ isActive }: { isActive: boolean }) =>
    `block rounded-md px-3 py-2 text-sm transition-colors ${
        isActive
            ? "bg-slate-800 font-medium text-white"
            : "text-slate-300 hover:bg-slate-800/60 hover:text-white"
    }`;

// AppShell : Provide the shared topbar, sidebar, page outlet, and footer for all routes.
export function AppShell() {
    const [menuOpen, setMenuOpen] = useState(false);
    const { user, authLoading, openAuthModal, logout } = useAuth();

    const closeMenu = () => setMenuOpen(false);

    return (
        <div className="flex min-h-screen flex-col bg-slate-950 text-slate-100">
            {/* Topbar */}
            <header className="sticky top-0 z-20 flex h-14 items-center justify-between border-b border-slate-800 bg-slate-900/95 px-4 backdrop-blur">
                <div className="flex items-center gap-3">
                    <button
                        type="button"
                        onClick={() => setMenuOpen((prev) => !prev)}
                        className="rounded border border-slate-700 px-2.5 py-1 text-sm text-slate-200 lg:hidden"
                        aria-label="Toggle navigation menu"
                    >
                        Menu
                    </button>
                    <Link to="/" className="text-lg font-bold tracking-tight text-white">
                        ASonBet
                    </Link>
                </div>

                {/* Auth & Balance controls */}
                <div className="flex items-center gap-3 text-sm">
                    {authLoading ? (
                        <span className="text-xs text-slate-400">Đang tải...</span>
                    ) : user ? (
                        <>
              <span className="rounded bg-slate-800 px-2.5 py-1 font-medium text-amber-300">
                {user.balance.toLocaleString("vi-VN")} coin
              </span>
                            <span className="hidden text-slate-300 sm:inline">{user.username}</span>
                            <button
                                type="button"
                                onClick={logout}
                                className="rounded border border-slate-700 px-2.5 py-1 text-xs text-slate-200 hover:bg-slate-800"
                            >
                                Đăng xuất
                            </button>
                        </>
                    ) : (
                        <button
                            type="button"
                            onClick={openAuthModal}
                            className="rounded bg-emerald-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-emerald-500"
                        >
                            Đăng nhập
                        </button>
                    )}
                </div>
            </header>

            <div className="flex flex-1">
                {/* Sidebar */}
                <aside
                    className={`${
                        menuOpen ? "block" : "hidden"
                    } w-56 shrink-0 border-r border-slate-800 bg-slate-900 p-4 lg:block`}
                >
                    <nav className="space-y-6">
                        <div className="space-y-1">
                            <p className="px-3 text-xs font-semibold tracking-wider text-slate-500 uppercase">
                                Chung
                            </p>
                            <NavLink to="/" end className={navLinkClass} onClick={closeMenu}>
                                Sảnh game
                            </NavLink>
                        </div>

                        <div className="space-y-1">
                            <p className="px-3 text-xs font-semibold tracking-wider text-slate-500 uppercase">
                                Originals
                            </p>
                            <NavLink to="/games/tothemoon" className={navLinkClass} onClick={closeMenu}>
                                To The Moon
                            </NavLink>
                            <NavLink to="/games/mines" className={navLinkClass} onClick={closeMenu}>
                                Mines
                            </NavLink>
                            <div className="flex items-center justify-between px-3 py-2 text-sm text-slate-500">
                                <span>Plinko</span>
                                <span className="text-xs">Sắp có</span>
                            </div>
                        </div>

                        <div className="space-y-1">
                            <p className="px-3 text-xs font-semibold tracking-wider text-slate-500 uppercase">
                                Khác
                            </p>
                            <div className="flex items-center justify-between px-3 py-2 text-sm text-slate-500">
                                <span>Bot Arena</span>
                                <span className="text-xs">Sắp có</span>
                            </div>
                            <NavLink to="/terms" className={navLinkClass} onClick={closeMenu}>
                                Điều khoản
                            </NavLink>
                        </div>
                    </nav>
                </aside>

                {/* Main content switches per route */}
                <main className="flex-1 p-4 md:p-6">
                    <Outlet />
                </main>
            </div>

            {/* Footer */}
            <footer className="border-t border-slate-800 px-4 py-3 text-center text-xs text-slate-500">
                Nền tảng giải trí mô phỏng — toàn bộ coin là ảo, không có giá trị quy đổi tiền thật.{" "}
                <Link to="/terms" className="underline hover:text-slate-300">
                    Xem điều khoản
                </Link>
            </footer>
        </div>
    );
}