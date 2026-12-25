import {
    createContext,
    useCallback,
    useContext,
    useEffect,
    useState,
    type ReactNode,
} from "react";
import { apiFetch } from "../../api/client";
import { AuthModal } from "../../components/AuthModal";
import type { User } from "../../types/api";

const TOKEN_KEY = "asonbet_token";

interface AuthContextValue {
    user: User | null;
    token: string | null;
    authLoading: boolean;
    updateBalance: (newBalance: number) => void;
    openAuthModal: () => void;
    logout: () => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

// AuthProvider : Hold shared session state, sync /api/auth/me, and render the single AuthModal.
export function AuthProvider({ children }: { children: ReactNode }) {
    const [token, setToken] = useState<string | null>(() => localStorage.getItem(TOKEN_KEY));
    const [user, setUser] = useState<User | null>(null);
    const [authLoading, setAuthLoading] = useState<boolean>(() => Boolean(localStorage.getItem(TOKEN_KEY)));
    const [authOpen, setAuthOpen] = useState(false);

    useEffect(() => {
        if (!token) {
            setUser(null);
            setAuthLoading(false);
            return;
        }

        let cancelled = false;
        setAuthLoading(true);

        apiFetch<{ user: User }>("/api/auth/me", { method: "GET" }, token)
            .then((data) => {
                if (!cancelled) {
                    setUser(data.user);
                }
            })
            .catch(() => {
                if (!cancelled) {
                    localStorage.removeItem(TOKEN_KEY);
                    setToken(null);
                    setUser(null);
                }
            })
            .finally(() => {
                if (!cancelled) {
                    setAuthLoading(false);
                }
            });

        return () => {
            cancelled = true;
        };
    }, [token]);

    const handleAuthenticated = useCallback((nextUser: User, nextToken: string) => {
        localStorage.setItem(TOKEN_KEY, nextToken);
        setToken(nextToken);
        setUser(nextUser);
        setAuthOpen(false);
    }, []);

    const updateBalance = useCallback((newBalance: number) => {
        setUser((prev) => (prev ? { ...prev, balance: newBalance } : prev));
    }, []);

    const openAuthModal = useCallback(() => {
        setAuthOpen(true);
    }, []);

    const logout = useCallback(() => {
        localStorage.removeItem(TOKEN_KEY);
        setToken(null);
        setUser(null);
    }, []);

    return (
        <AuthContext.Provider
            value={{ user, token, authLoading, updateBalance, openAuthModal, logout }}
        >
            {children}
            <AuthModal
                isOpen={authOpen}
                onClose={() => setAuthOpen(false)}
                onAuthenticated={handleAuthenticated}
            />
        </AuthContext.Provider>
    );
}

// useAuth : Access the shared auth state from any layout or routed page.
export function useAuth(): AuthContextValue {
    const ctx = useContext(AuthContext);
    if (!ctx) {
        throw new Error("useAuth must be used inside AuthProvider");
    }
    return ctx;
}