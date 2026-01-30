import { useState } from "react";
import FiltersModal from "./FiltersModal";
import { Button } from "./ui/button";

interface Filters {
	category: string;
	store: string;
}

interface Store {
	store_id: string;
	name: string;
	address?: string;
}

interface Category {
	category_id: string;
	name: string;
}

interface SearchBarProps {
	categories: Category[];
	stores: Store[];
	onApplyFilters: (filters: Filters) => void;
	currentFilters?: Filters;
}

export default function SearchBar({
	categories,
	stores,
	onApplyFilters,
	currentFilters,
}: SearchBarProps) {
	const [isModalOpen, setIsModalOpen] = useState(false);
	const [selectedStore, setSelectedStore] = useState(
		currentFilters?.store || (stores.length > 0 ? stores[0].store_id : ""),
	);

	const openModal = () => setIsModalOpen(true);
	const closeModal = () => setIsModalOpen(false);

	const handleStoreChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
		const newStore = e.target.value;
		setSelectedStore(newStore);
		onApplyFilters({
			category: currentFilters?.category || "All Categories",
			store: newStore,
		});
	};

	const handleApplyFilters = (filters: Filters) => {
		setSelectedStore(filters.store);
		onApplyFilters(filters);
	};

	return (
		<div className="mb-8">
			<div className="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 sm:gap-4 bg-white rounded-xl shadow-md border border-green-200 p-4">
				{/* Store Selector */}
				<div className="sm:w-48">
					<select
						value={selectedStore}
						onChange={handleStoreChange}
						className="w-full px-4 py-2 border border-green-300 rounded-lg bg-white text-green-800 font-medium hover:border-green-500 focus:outline-none focus:ring-2 focus:ring-green-500 transition-all"
					>
						{stores.map((store) => (
							<option key={store.store_id} value={store.store_id}>
								{store.name}
							</option>
						))}
					</select>
				</div>

				<Button
					variant="default"
					size="sm"
					onClick={openModal}
					className="shrink-0 bg-green-700 hover:bg-green-800 text-white border-green-700 hover:border-green-800 shadow-sm hover:shadow-md transition-all duration-200 font-medium"
				>
					<svg
						className="w-4 h-4 mr-2"
						fill="none"
						stroke="currentColor"
						viewBox="0 0 24 24"
					>
						<path
							strokeLinecap="round"
							strokeLinejoin="round"
							strokeWidth={2}
							d="M3 4a1 1 0 011-1h16a1 1 0 011 1v2.586a1 1 0 01-.293.707l-6.414 6.414a1 1 0 00-.293.707V17l-4 4v-6.586a1 1 0 00-.293-.707L3.293 7.293A1 1 0 013 6.586V4z"
						/>
					</svg>
					Filters
				</Button>
				<FiltersModal
					isOpen={isModalOpen}
					onClose={closeModal}
					categories={categories}
					stores={stores}
					onApplyFilters={handleApplyFilters}
					initialFilters={currentFilters}
				/>
			</div>
		</div>
	);
}
