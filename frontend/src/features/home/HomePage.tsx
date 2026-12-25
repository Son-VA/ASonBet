import { Link } from "react-router";

interface GameCardItem {
    title: string;
    category: string;
    description: string;
    path?: string;
}

const GAMES: GameCardItem[] = [
    {
        title: "To The Moon",
        category: "Fast Game",
        description: "Chốt lời trước khi đồ thị rơi. Có phòng chơi realtime và bot.",
        path: "/games/tothemoon",
    },
    {
        title: "Mines",
        category: "Fast Game",
        description: "Lật ô an toàn theo nhiều kích thước lưới (3x3 đến 8x8).",
        path: "/games/mines",
    },
    {
        title: "Plinko",
        category: "Fast Game",
        description: "Thả bóng rơi qua chốt — đang phát triển.",
    },
    {
        title: "Blackjack",
        category: "Card Game",
        description: "Xì dách với bot dealer — đang phát triển.",
    },
];

// HomePage : Render the main game lobby with category cards linking to each sub-page.
export function HomePage() {
    return (
        <div className="mx-auto max-w-5xl space-y-6">
            <section className="rounded-lg border border-slate-800 bg-slate-900 p-5">
                <h1 className="text-2xl font-bold text-white">Sảnh game ASonBet</h1>
                <p className="mt-1 text-sm text-slate-400">
                    Chọn một trò chơi để bắt đầu với coin ảo miễn phí. Không cá cược tiền thật.
                </p>
            </section>

            <section className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {GAMES.map((game) => {
                    const cardBody = (
                        <>
                            <span className="text-xs font-medium text-slate-400">{game.category}</span>
                            <h2 className="mt-1 text-lg font-semibold text-white">{game.title}</h2>
                            <p className="mt-2 text-sm text-slate-400">{game.description}</p>
                            <span className="mt-4 inline-block text-xs font-medium text-emerald-400">
                {game.path ? "Vào chơi →" : "Sắp ra mắt"}
              </span>
                        </>
                    );

                    if (!game.path) {
                        return (
                            <div
                                key={game.title}
                                className="rounded-lg border border-slate-800/70 bg-slate-900/40 p-4 opacity-60"
                            >
                                {cardBody}
                            </div>
                        );
                    }

                    return (
                        <Link
                            key={game.title}
                            to={game.path}
                            className="rounded-lg border border-slate-800 bg-slate-900 p-4 transition-colors hover:border-slate-600 hover:bg-slate-800/80"
                        >
                            {cardBody}
                        </Link>
                    );
                })}
            </section>
        </div>
    );
}