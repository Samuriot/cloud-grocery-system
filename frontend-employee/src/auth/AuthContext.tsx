import React, {
    createContext,
    useContext,
    useEffect,
    useMemo,
    useState,
} from "react";
import { useLocation, useNavigate } from "react-router-dom";

const domain = import.meta.env.VITE_COGNITO_DOMAIN as string;
const clientId = import.meta.env.VITE_COGNITO_CLIENT_ID as string;
const redirectUri = import.meta.env.VITE_REDIRECT_URI as string;
const logoutUri = import.meta.env.VITE_LOGOUT_URI as string;
const scopes =
	(import.meta.env.VITE_COGNITO_SCOPES as string) || "openid profile email";

const loginUrl = `https://${domain}/login?client_id=${encodeURIComponent(clientId)}&response_type=token&scope=${encodeURIComponent(scopes)}&redirect_uri=${encodeURIComponent(redirectUri)}`;
const logoutUrl = `https://${domain}/logout?client_id=${encodeURIComponent(clientId)}&logout_uri=${encodeURIComponent(logoutUri)}&response_type=token`;

export type AuthState = {
	accessToken: string | null;
	idToken: string | null;
	expiresAt: number | null;
};

type AuthContextType = {
	auth: AuthState;
	login: () => void;
	logout: () => void;
	setTokens: (data: AuthState) => void;
};

const AuthContext = createContext<AuthContextType | undefined>(undefined);

const STORAGE_KEY = "employee-auth";

function loadStored(): AuthState {
	try {
		const raw = localStorage.getItem(STORAGE_KEY);
		if (!raw) return { accessToken: null, idToken: null, expiresAt: null };
		return JSON.parse(raw) as AuthState;
	} catch {
		return { accessToken: null, idToken: null, expiresAt: null };
	}
}

export function AuthProvider({ children }: { children: React.ReactNode }) {
	const [auth, setAuth] = useState<AuthState>(loadStored);
	const navigate = useNavigate();

	useEffect(() => {
		localStorage.setItem(STORAGE_KEY, JSON.stringify(auth));
	}, [auth]);

	const login = () => {
		window.location.href = loginUrl;
	};

	const logout = () => {
		setAuth({ accessToken: null, idToken: null, expiresAt: null });
		localStorage.removeItem(STORAGE_KEY);
		window.location.href = logoutUrl;
	};

	const setTokens = (data: AuthState) => {
		setAuth(data);
	};

	const value = useMemo(() => ({ auth, login, logout, setTokens }), [auth]);

	return (
		<AuthContext.Provider value={value}>{children}</AuthContext.Provider>
	);
}

export function useAuth() {
	const ctx = useContext(AuthContext);
	if (!ctx) throw new Error("useAuth must be used within AuthProvider");
	return ctx;
}

export function RequireAuth({ children }: { children: React.ReactNode }) {
	const { auth } = useAuth();
	const location = useLocation();

	const isValid =
		auth.accessToken &&
		auth.expiresAt &&
		auth.expiresAt * 1000 > Date.now();
	if (!isValid) {
		return <NavigateToLogin from={location.pathname + location.search} />;
	}
	return <>{children}</>;
}

function NavigateToLogin({ from }: { from: string }) {
	const navigate = useNavigate();
	useEffect(() => {
		navigate("/login", { replace: true, state: { from } });
	}, [navigate, from]);
	return null;
}
