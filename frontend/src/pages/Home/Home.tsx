import SearchBar from "@/components/SearchBar";
import Header from "../../components/Header";
import ProductGrid from "../../components/ProductGrid";
import ResultsHeader from "../../components/ResultsHeader";
import { useProducts } from "../../hooks/useProducts";

export default function Home() {
	const {
		categories,
		stores,
		currentFilters,
		filteredProducts,
		inventoryMap,
		saleMap,
		categoryMap,
		handleApplyFilters,
	} = useProducts();

	const currentStoreName =
		stores.find((s) => s.store_id === currentFilters.store)?.name ||
		currentFilters.store;
	const currentCategoryName =
		currentFilters.category === "All Categories"
			? "All Products"
			: currentFilters.category;

	return (
		<>
			<Header />
			<main className="max-w-7xl mx-auto px-4 py-8">
				<SearchBar
					categories={categories}
					stores={stores}
					onApplyFilters={handleApplyFilters}
					currentFilters={currentFilters}
				/>
				<ResultsHeader
					categoryName={currentCategoryName}
					storeName={currentStoreName}
					productCount={filteredProducts.length}
				/>
				<ProductGrid
					products={filteredProducts}
					inventoryMap={inventoryMap}
					saleMap={saleMap}
					categoryMap={categoryMap}
				/>
			</main>
		</>
	);
}
