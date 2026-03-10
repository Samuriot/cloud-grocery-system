import type { ChangeEvent } from "react";
import { useEffect, useState } from "react";
import { useAuth } from "../auth/AuthContext";
import { api } from "../services/api";
import type { Category, Report, ReportSchedule, Store } from "../types";

const LOOKBACK_LABELS: Record<string, string> = {
	hour: "Previous Hour",
	day: "Previous Day",
	week: "Previous Week",
};
const FREQUENCY_LABELS: Record<string, string> = {
	minute: "Every Minute",
	hour: "Every Hour",
	day: "Every Day",
};

export default function Reports() {
	const { auth, logout } = useAuth();
	const token = auth.accessToken;

	const [schedules, setSchedules] = useState<ReportSchedule[]>([]);
	const [stores, setStores] = useState<Store[]>([]);
	const [categories, setCategories] = useState<Category[]>([]);
	const [loading, setLoading] = useState(false);
	const [error, setError] = useState<string | null>(null);

	// Form state
	const [name, setName] = useState("");
	const [lookback, setLookback] = useState("hour");
	const [frequency, setFrequency] = useState("minute");
	const [filterType, setFilterType] = useState("store");
	const [filterValue, setFilterValue] = useState("");

	// Report list for a selected schedule
	const [selectedScheduleId, setSelectedScheduleId] = useState<string | null>(
		null,
	);
	const [reports, setReports] = useState<Report[]>([]);
	const [reportsLoading, setReportsLoading] = useState(false);

	// Bootstrap – fetch schedules, stores, categories
	useEffect(() => {
		async function bootstrap() {
			setLoading(true);
			setError(null);
			try {
				const headers = { Authorization: `Bearer ${token}` };
				const [schedRes, storesRes, catRes] = await Promise.all([
					api.get<ReportSchedule[]>("/api/reports/schedules", {
						headers,
					}),
					api.get<Store[]>("/api/stores"),
					api.get<Category[]>("/api/categories"),
				]);
				setSchedules(schedRes.data || []);
				setStores(storesRes.data || []);
				setCategories(catRes.data || []);
				// Default filter value
				if (storesRes.data?.length)
					setFilterValue(storesRes.data[0].store_id);
			} catch (err: any) {
				setError(err?.message || "Failed to load data");
			} finally {
				setLoading(false);
			}
		}
		bootstrap();
	}, []);

	// When filterType changes reset filterValue to first option
	useEffect(() => {
		if (filterType === "store" && stores.length) {
			setFilterValue(stores[0].store_id);
		} else if (filterType === "category" && categories.length) {
			setFilterValue(categories[0].category_id);
		}
	}, [filterType, stores, categories]);

	// ---------- Actions ----------
	const handleCreate = async () => {
		if (!token || !name.trim()) return;
		try {
			setError(null);
			const headers = { Authorization: `Bearer ${token}` };
			const res = await api.post<ReportSchedule>(
				"/api/reports/schedules",
				{
					name: name.trim(),
					lookback_window: lookback,
					frequency,
					filter_type: filterType,
					filter_value: filterValue,
				},
				{ headers },
			);
			setSchedules((prev) => [res.data, ...prev]);
			setName("");
		} catch (err: any) {
			setError(err?.response?.data?.error || "Failed to create schedule");
		}
	};

	const handleDelete = async (id: string) => {
		if (!token) return;
		try {
			setError(null);
			const headers = { Authorization: `Bearer ${token}` };
			await api.delete(`/api/reports/schedules/${id}`, { headers });
			setSchedules((prev) => prev.filter((s) => s.schedule_id !== id));
			if (selectedScheduleId === id) {
				setSelectedScheduleId(null);
				setReports([]);
			}
		} catch (err: any) {
			setError(err?.response?.data?.error || "Failed to delete schedule");
		}
	};

	const handleViewReports = async (id: string) => {
		if (!token) return;
		setSelectedScheduleId(id);
		setReportsLoading(true);
		try {
			setError(null);
			const headers = { Authorization: `Bearer ${token}` };
			const res = await api.get<Report[]>(
				`/api/reports/schedules/${id}/reports`,
				{ headers },
			);
			setReports(res.data || []);
		} catch (err: any) {
			setError(err?.response?.data?.error || "Failed to load reports");
		} finally {
			setReportsLoading(false);
		}
	};

	const handleDownload = async (s3Key: string) => {
		if (!token) return;
		try {
			setError(null);
			const headers = { Authorization: `Bearer ${token}` };
			const res = await api.get<{ url: string }>(
				"/api/reports/download",
				{
					headers,
					params: { key: s3Key },
				},
			);
			window.open(res.data.url, "_blank");
		} catch (err: any) {
			setError(
				err?.response?.data?.error || "Failed to get download link",
			);
		}
	};

	// ---------- Helpers ----------
	const filterLabel = (s: ReportSchedule) => {
		if (s.filter_type === "store") {
			const store = stores.find((st) => st.store_id === s.filter_value);
			return store ? store.name : s.filter_value;
		}
		const cat = categories.find((c) => c.category_id === s.filter_value);
		return cat ? cat.name : s.filter_value;
	};

	const fmtDate = (ts: number) => {
		if (!ts) return "—";
		return new Date(ts * 1000).toLocaleString();
	};

	// ---------- Render ----------
	return (
		<div className="page">
			<header className="topbar">
				<div>
					<h1>Report Scheduling</h1>
					<p>Schedule and view recurring sales reports</p>
				</div>
				<button onClick={logout} className="btn">
					Logout
				</button>
			</header>

			{error && <div className="error">{error}</div>}
			{loading && <div className="card">Loading…</div>}

			{/* -------- Create Schedule Form -------- */}
			<div className="card">
				<h2>Create Report Schedule</h2>
				<div className="form-grid">
					<label>
						Name
						<input
							className="input"
							value={name}
							onChange={(e: ChangeEvent<HTMLInputElement>) =>
								setName(e.target.value)
							}
							placeholder="e.g. Weekly Seattle Report"
						/>
					</label>

					<label>
						Lookback Window
						<select
							className="input"
							value={lookback}
							onChange={(e: ChangeEvent<HTMLSelectElement>) =>
								setLookback(e.target.value)
							}
						>
							{Object.entries(LOOKBACK_LABELS).map(([k, v]) => (
								<option key={k} value={k}>
									{v}
								</option>
							))}
						</select>
					</label>

					<label>
						Frequency
						<select
							className="input"
							value={frequency}
							onChange={(e: ChangeEvent<HTMLSelectElement>) =>
								setFrequency(e.target.value)
							}
						>
							{Object.entries(FREQUENCY_LABELS).map(([k, v]) => (
								<option key={k} value={k}>
									{v}
								</option>
							))}
						</select>
					</label>

					<label>
						Filter By
						<select
							className="input"
							value={filterType}
							onChange={(e: ChangeEvent<HTMLSelectElement>) =>
								setFilterType(e.target.value)
							}
						>
							<option value="store">Store</option>
							<option value="category">Category</option>
						</select>
					</label>

					<label>
						{filterType === "store" ? "Store" : "Category"}
						<select
							className="input"
							value={filterValue}
							onChange={(e: ChangeEvent<HTMLSelectElement>) =>
								setFilterValue(e.target.value)
							}
						>
							{filterType === "store"
								? stores.map((s) => (
										<option
											key={s.store_id}
											value={s.store_id}
										>
											{s.name}
										</option>
									))
								: categories.map((c) => (
										<option
											key={c.category_id}
											value={c.category_id}
										>
											{c.name}
										</option>
									))}
						</select>
					</label>
				</div>

				<div style={{ marginTop: 12 }}>
					<button
						className="btn primary"
						onClick={handleCreate}
						disabled={!name.trim()}
					>
						Create Schedule
					</button>
				</div>
			</div>

			{/* -------- Schedules Table -------- */}
			{!loading && (
				<div className="card">
					<h2>Active Schedules</h2>
					<table className="table">
						<thead>
							<tr>
								<th>Name</th>
								<th>Lookback</th>
								<th>Frequency</th>
								<th>Filter</th>
								<th>Status</th>
								<th>Last Run</th>
								<th>Actions</th>
							</tr>
						</thead>
						<tbody>
							{schedules.map((s) => (
								<tr key={s.schedule_id}>
									<td>{s.name}</td>
									<td>
										{LOOKBACK_LABELS[s.lookback_window] ||
											s.lookback_window}
									</td>
									<td>
										{FREQUENCY_LABELS[s.frequency] ||
											s.frequency}
									</td>
									<td>
										{s.filter_type === "store"
											? "Store"
											: "Category"}
										: {filterLabel(s)}
									</td>
									<td>
										<span className={`badge ${s.status}`}>
											{s.status}
										</span>
									</td>
									<td>{fmtDate(s.last_run_at)}</td>
									<td className="row">
										<button
											className="btn"
											onClick={() =>
												handleViewReports(s.schedule_id)
											}
										>
											Reports
										</button>
										<button
											className="btn danger"
											onClick={() =>
												handleDelete(s.schedule_id)
											}
										>
											Delete
										</button>
									</td>
								</tr>
							))}
							{schedules.length === 0 && (
								<tr>
									<td colSpan={7}>No schedules yet.</td>
								</tr>
							)}
						</tbody>
					</table>
				</div>
			)}

			{/* -------- Reports for selected schedule -------- */}
			{selectedScheduleId && (
				<div className="card">
					<h2>
						Generated Reports{" "}
						<small style={{ fontWeight: 400, color: "#64748b" }}>
							(
							{
								schedules.find(
									(s) => s.schedule_id === selectedScheduleId,
								)?.name
							}
							)
						</small>
					</h2>
					{reportsLoading && <p>Loading reports…</p>}
					{!reportsLoading && (
						<table className="table">
							<thead>
								<tr>
									<th>Generated At</th>
									<th>Window Start</th>
									<th>Window End</th>
									<th>Products</th>
									<th>Actions</th>
								</tr>
							</thead>
							<tbody>
								{reports.map((r) => (
									<tr key={r.report_id}>
										<td>{fmtDate(r.generated_at)}</td>
										<td>{fmtDate(r.lookback_start)}</td>
										<td>{fmtDate(r.lookback_end)}</td>
										<td>{r.record_count}</td>
										<td>
											<button
												className="btn primary"
												onClick={() =>
													handleDownload(r.s3_key)
												}
											>
												Download CSV
											</button>
										</td>
									</tr>
								))}
								{reports.length === 0 && (
									<tr>
										<td colSpan={5}>
											No reports generated yet.
										</td>
									</tr>
								)}
							</tbody>
						</table>
					)}
				</div>
			)}
		</div>
	);
}
