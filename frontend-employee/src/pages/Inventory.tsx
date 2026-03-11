import type { ChangeEvent } from "react";
import { useEffect, useMemo, useState } from "react";
import { useAuth } from "../auth/AuthContext";
import { api } from "../services/api";
import type { InventoryItem, Product, Store } from "../types";

export default function Inventory() {
	const { auth, logout } = useAuth();
	const [stores, setStores] = useState<Store[]>([]);
	const [products, setProducts] = useState<Product[]>([]);
	const [inventory, setInventory] = useState<InventoryItem[]>([]);
	const [selectedStore, setSelectedStore] = useState<string>("");
	const [loading, setLoading] = useState(false);
	const [error, setError] = useState<string | null>(null);
	const [addSelection, setAddSelection] = useState<string>("");
	const [addQty, setAddQty] = useState<number>(0);

	const token = auth.accessToken;

	useEffect(() => {
		async function bootstrap() {
			setError(null);
			setLoading(true);
			try {
				const [storesRes, productsRes] = await Promise.all([
					api.get<Store[]>("/api/stores"),
					api.get<Product[]>("/api/products"),
				]);
				setStores(storesRes.data || []);
				setProducts(productsRes.data || []);
				if (!selectedStore && storesRes.data?.length) {
					setSelectedStore(storesRes.data[0].store_id);
				}
			} catch (err: any) {
				setError(err?.message || "Failed to load data");
			} finally {
				setLoading(false);
			}
		}
		bootstrap();
		// eslint-disable-next-line react-hooks/exhaustive-deps
	}, []);

	useEffect(() => {
		async function loadInventory() {
			if (!selectedStore) return;
			setLoading(true);
			setError(null);
			try {
				const invRes = await api.get<InventoryItem[]>(
					`/api/stores/${selectedStore}/inventory`,
				);
				setInventory(invRes.data || []);
			} catch (err: any) {
				setError(err?.message || "Failed to load inventory");
			} finally {
				setLoading(false);
			}
		}
		loadInventory();
	}, [selectedStore]);

	const inventoryMap = useMemo(() => {
		const m = new Map<string, InventoryItem>();
		inventory.forEach((i: InventoryItem) => m.set(i.product_id, i));
		return m;
	}, [inventory]);

	const addableProducts = useMemo(() => {
		return products.filter((p: Product) => !inventoryMap.has(p.product_id));
	}, [products, inventoryMap]);

	const handleUpdateQty = async (productId: string, quantity: number) => {
		if (!token) return;
		try {
			setError(null);
			await api.put(
				`/api/stores/${selectedStore}/inventory/${productId}`,
				{ quantity },
				{ headers: { Authorization: `Bearer ${token}` } },
			);
			setInventory((prev: InventoryItem[]) =>
				prev.map((i: InventoryItem) =>
					i.product_id === productId ? { ...i, quantity } : i,
				),
			);
		} catch (err: any) {
			setError(err?.response?.data?.error || "Failed to update quantity");
		}
	};

	const handleAdd = async () => {
		if (!token || !addSelection) return;
		try {
			setError(null);
			await api.post(
				`/api/stores/${selectedStore}/inventory`,
				{ product_id: addSelection, quantity: addQty },
				{ headers: { Authorization: `Bearer ${token}` } },
			);
			setInventory((prev: InventoryItem[]) => [
				...prev,
				{
					store_id: selectedStore,
					product_id: addSelection,
					quantity: addQty,
					last_updated: Date.now(),
				},
			]);
			setAddSelection("");
			setAddQty(0);
		} catch (err: any) {
			setError(err?.response?.data?.error || "Failed to add product");
		}
	};

	const handleRemove = async (productId: string) => {
		if (!token) return;
		try {
			setError(null);
			await api.delete(
				`/api/stores/${selectedStore}/inventory/${productId}`,
				{
					headers: { Authorization: `Bearer ${token}` },
				},
			);
			setInventory((prev: InventoryItem[]) =>
				prev.filter((i: InventoryItem) => i.product_id != productId),
			);
		} catch (err: any) {
			setError(err?.response?.data?.error || "Failed to remove product");
		}
	};

	return (
		<div className="page">
			<header className="topbar">
				<div>
					<h1>Inventory Management</h1>
					<p>Employee-only portal</p>
				</div>
				<div className="row">
					<label>
						Store
						<select
							value={selectedStore}
							onChange={(e: ChangeEvent<HTMLSelectElement>) =>
								setSelectedStore(e.target.value)
							}
							className="input"
						>
							{stores.map((s) => (
								<option key={s.store_id} value={s.store_id}>
									{s.name}
								</option>
							))}
						</select>
					</label>
					<button onClick={logout} className="btn">
						Logout
					</button>
				</div>
			</header>

			{error && <div className="error">{error}</div>}
			{loading && <div className="card">Loading…</div>}

			{!loading && (
				<div className="card">
					<h2>Current Inventory</h2>
					<table className="table">
						<thead>
							<tr>
								<th>Product</th>
								<th>Quantity</th>
								<th>Actions</th>
							</tr>
						</thead>
						<tbody>
							{inventory.map((item) => {
								const product = products.find(
									(p) => p.product_id === item.product_id,
								);
								return (
									<tr key={item.product_id}>
										<td>
											<div className="stack">
												<strong>
													{product?.name ||
														item.product_id}
												</strong>
												<small>
													{product?.description}
												</small>
											</div>
										</td>
										<td>
											<input
												type="number"
												className="input"
												value={item.quantity}
												min={0}
												onChange={(
													e: ChangeEvent<HTMLInputElement>,
												) =>
													handleUpdateQty(
														item.product_id,
														Number(e.target.value),
													)
												}
											/>
										</td>
										<td>
											<button
												className="btn danger"
												onClick={() =>
													handleRemove(
														item.product_id,
													)
												}
											>
												Remove
											</button>
										</td>
									</tr>
								);
							})}
							{inventory.length === 0 && (
								<tr>
									<td colSpan={3}>No items yet.</td>
								</tr>
							)}
						</tbody>
					</table>
				</div>
			)}

			<div className="card">
				<h2>Add Product to Store</h2>
				<div className="row">
					<select
						className="input"
						value={addSelection}
						onChange={(e: ChangeEvent<HTMLSelectElement>) =>
							setAddSelection(e.target.value)
						}
					>
						<option value="">Select product</option>
						{addableProducts.map((p: Product) => (
							<option key={p.product_id} value={p.product_id}>
								{p.name}
							</option>
						))}
					</select>
					<input
						className="input"
						type="number"
						min={0}
						value={addQty}
						onChange={(e: ChangeEvent<HTMLInputElement>) =>
							setAddQty(Number(e.target.value))
						}
						placeholder="Quantity"
					/>
					<button
						className="btn primary"
						onClick={handleAdd}
						disabled={!addSelection}
					>
						Add
					</button>
				</div>
			</div>
		</div>
	);
}
