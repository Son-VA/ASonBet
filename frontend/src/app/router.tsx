import { createBrowserRouter } from "react-router";
import { AppShell } from "../components/layout/AppShell";
import { useAuth } from "../features/auth/AuthContext";
import { HomePage } from "../features/home/HomePage";
import { TermsPage } from "../features/legal/TermsPage";
import { MinesPage } from "../features/mines/MinesPage";
import { ToTheMoonPage } from "../features/tothemoon/ToTheMoonPage";
import { NotFoundPage } from "../pages/NotFoundPage";

// ToTheMoonRoute : Bind shared AuthContext values to ToTheMoonPage props.
function ToTheMoonRoute() {
    const { user, token, updateBalance, openAuthModal } = useAuth();
    return (
        <ToTheMoonPage
            user={user}
            token={token}
            onBalanceChange={updateBalance}
            onRequireLogin={openAuthModal}
        />
    );
}

export const router = createBrowserRouter([
    {
        path: "/",
        element: <AppShell />,
        children: [
            { index: true, element: <HomePage /> },
            { path: "games/tothemoon", element: <ToTheMoonRoute /> },
            { path: "games/mines", element: <MinesPage /> },
            { path: "terms", element: <TermsPage /> },
            { path: "*", element: <NotFoundPage /> },
        ],
    },
]);