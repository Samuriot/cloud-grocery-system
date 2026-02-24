import { Navigate, Route, Routes } from "react-router-dom";
import { AuthProvider, RequireAuth } from "./auth/AuthContext";
import Callback from "./pages/Callback";
import Inventory from "./pages/Inventory";
import Login from "./pages/Login";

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
							<Inventory />
						</RequireAuth>
					}
				/>
				<Route path="*" element={<Navigate to="/" replace />} />
			</Routes>
		</AuthProvider>
	);
}
