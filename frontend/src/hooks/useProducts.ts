import axios from "axios";
import { useEffect, useMemo, useState } from "react";
import type {
	Category,
	Filters,
	Inventory,
	Product,
	Sale,
	Store,
} from "../types";

const BACKEND_URL = import.meta.env.VITE_BACKEND_URL || "http://localhost:3000";

export function useProducts() {
	const [products, setProducts] = useState<Product[]>([]);
	const [categories, setCategories] = useState<Category[]>([]);
	const [stores, setStores] = useState<Store[]>([]);
	const [storeInventory, setStoreInventory] = useState<Inventory[]>([]);
	const [sales, setSales] = useState<Sale[]>([]);
	const [currentFilters, setCurrentFilters] = useState<Filters>({
		category: "All Categories",
		store: "",
	});

	// Fetch initial data
	useEffect(() => {
		axios
			.get(`${BACKEND_URL}/api/products`)
			.then((response) => {
				setProducts(response.data);
				console.log("Products: ", response.data);
				if (response.data.length > 0) {
					console.log("First product structure: ", response.data[0]);
					console.log(
						"First product description: ",
						response.data[0].description,
					);
				}
			})
			.catch((error) => {
				console.error("Product Error: ", error);
			});
		axios
			.get(`${BACKEND_URL}/api/categories`)
			.then((response) => {
				setCategories(response.data);
				console.log("Categories: ", response.data);
			})
			.catch((error) => {
				console.error("Category Error: ", error);
			});
		axios
			.get(`${BACKEND_URL}/api/stores`)
			.then((response) => {
				setStores(response.data);
				if (response.data.length > 0) {
					setCurrentFilters((prev) => ({
						...prev,
						store: response.data[0].store_id,
					}));
				}
				console.log("Stores: ", response.data);
			})
			.catch((error) => {
				console.error("Stores Error: ", error);
			});
	}, []);

	// Fetch inventory and sales when store changes
	useEffect(() => {
		if (!currentFilters.store) return;

		axios
			.get(`${BACKEND_URL}/api/stores/${currentFilters.store}/inventory`)
			.then((response) => {
				setStoreInventory(response.data || []);
				console.log("Inventory: ", response.data);
			})
			.catch((error) => {
				console.error("Inventory Error: ", error);
				setStoreInventory([]);
			});

		axios
			.get(`${BACKEND_URL}/api/stores/${currentFilters.store}/sales`)
			.then((response) => {
				setSales(response.data || []);
				console.log("Sales: ", response.data);
			})
			.catch((error) => {
				console.error("Sales Error: ", error);
				setSales([]);
			});
	}, [currentFilters.store]);

	// Create inventory map for quick lookup
	const inventoryMap = useMemo(() => {
		const map = new Map<string, Inventory>();
		storeInventory.forEach((item) => {
			map.set(item.product_id, item);
		});
		return map;
	}, [storeInventory]);

	// Create sales map for quick lookup (product_id -> Sale)
	const saleMap = useMemo(() => {
		const map = new Map<string, Sale>();
		console.log("Creating saleMap from sales:", sales);
		sales.forEach((sale) => {
			console.log(`Processing sale ${sale.sale_id}:`, sale);
			if (!sale.product_ids) {
				console.warn(`Sale ${sale.sale_id} has no product_ids`);
				return;
			}
			sale.product_ids.forEach((productId) => {
				// Store the sale with the highest discount if multiple sales apply
				const existing = map.get(productId);
				if (!existing || sale.sale_percent > existing.sale_percent) {
					console.log(
						`Applying sale ${sale.sale_id} (${sale.sale_percent}%) to product ${productId}`,
					);
					map.set(productId, sale);
				}
			});
		});
		console.log("Final saleMap:", map);
		return map;
	}, [sales]);

	// Filter products based on current filters
	const filteredProducts = useMemo(() => {
		return products.filter((product) => {
			// Category filter
			if (currentFilters.category !== "All Categories") {
				const productCategories = product.category_ids || [];
				if (!productCategories.includes(currentFilters.category)) {
					return false;
				}
			}

			return true;
		});
	}, [products, currentFilters]);

	// Create a mapping of category IDs to names
	const categoryMap = useMemo(() => {
		const map = new Map<string, string>();
		categories.forEach((cat) => {
			map.set(cat.category_id, cat.name);
		});
		return map;
	}, [categories]);

	const handleApplyFilters = (filters: Filters) => {
		setCurrentFilters(filters);
	};

	return {
		products,
		categories,
		stores,
		storeInventory,
		sales,
		currentFilters,
		filteredProducts,
		inventoryMap,
		saleMap,
		categoryMap,
		handleApplyFilters,
	};
}
