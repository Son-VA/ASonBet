import { Link } from "react-router";

// NotFoundPage : Handle unknown URLs cleanly with a link back to the lobby.
export function NotFoundPage() {
    return (
        <div className="flex min-h-[60vh] flex-col items-center justify-center gap-3 text-center">
            <h1 className="text-3xl font-bold text-white">404</h1>
            <p className="text-sm text-slate-400">Không tìm thấy trang bạn yêu cầu.</p>
            <Link to="/" className="rounded-md bg-slate-800 px-4 py-2 text-sm text-white hover:bg-slate-700">
                Quay về Sảnh game
            </Link>
        </div>
    );
}