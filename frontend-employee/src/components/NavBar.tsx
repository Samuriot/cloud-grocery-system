import { useLocation, useNavigate } from "react-router-dom";

export default function NavBar() {
	const navigate = useNavigate();
	const { pathname } = useLocation();

	return (
		<nav className="navbar">
			<button
				className={`nav-link${pathname === "/" ? " active" : ""}`}
				onClick={() => navigate("/")}
			>
				Inventory
			</button>
			<button
				className={`nav-link${pathname === "/reports" ? " active" : ""}`}
				onClick={() => navigate("/reports")}
			>
				Reports
			</button>
		</nav>
	);
}
