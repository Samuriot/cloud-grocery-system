import { Navigate, Route, Routes } from "react-router-dom";
import { AuthProvider, RequireAuth } from "./auth/AuthContext";
import NavBar from "./components/NavBar";
import Callback from "./pages/Callback";
import Inventory from "./pages/Inventory";
import Login from "./pages/Login";
import Reports from "./pages/Reports";

export default function App() {
	return (
		<AuthProvider>
			<Routes>
				<Route path="/login" element={<Login />} />
				<Route path="/callback" element={<Callback />} />
				<Route
					path="/"
					element={
						<RequireAuth>
							<NavBar />
							<Inventory />
						</RequireAuth>
					}
				/>
				<Route
					path="/reports"
					element={
						<RequireAuth>
							<NavBar />
							<Reports />
						</RequireAuth>
					}
				/>
				<Route path="*" element={<Navigate to="/" replace />} />
			</Routes>
		</AuthProvider>
	);
}
