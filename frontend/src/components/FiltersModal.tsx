import { useState } from "react";
import { Button } from "./ui/button";
import {
	Card,
	CardAction,
	CardContent,
	CardDescription,
	CardFooter,
	CardHeader,
	CardTitle,
} from "./ui/card";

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

interface FiltersModalProps {
	isOpen: boolean;
	onClose: () => void;
	categories: Category[];
	stores: Store[];
	onApplyFilters: (filters: Filters) => void;
	initialFilters?: Filters;
}

export default function FiltersModal({
	isOpen,
	onClose,
	categories,
	stores,
	onApplyFilters,
	initialFilters,
}: FiltersModalProps) {
	const [filters, setFilters] = useState<Filters>(() => ({
		category: initialFilters?.category || "All Categories",
		store: initialFilters?.store || "All Stores",
	}));

	const handleCancel = () => {
		// Reset to initial filters on cancel
		setFilters({
			category: initialFilters?.category || "All Categories",
			store: initialFilters?.store || "All Stores",
		});
		onClose();
	};

	const handleReset = () => {
		// Reset all filters to defaults and apply them
		const resetFilters = {
			category: "All Categories",
			store: "All Stores",
		};
		onApplyFilters(resetFilters);
		onClose();
	};

	const handleApplyFilters = () => {
		onApplyFilters(filters);
		onClose();
	};

	if (!isOpen) return null;

	return (
		<div
			className="fixed inset-0 bg-black/30 backdrop-blur-sm flex items-center justify-center z-50"
			onClick={onClose}
		>
			<Card
				className="w-full max-w-md mx-4"
				onClick={(e) => e.stopPropagation()}
			>
				<CardHeader>
					<CardTitle>Filters</CardTitle>
					<CardDescription>
						Customize your search filters
					</CardDescription>
					<CardAction>
						<Button size="icon" onClick={handleCancel}>
							×
						</Button>
					</CardAction>
				</CardHeader>
				<CardContent>
					<div className="space-y-4">
						<div>
							<label className="text-sm font-medium">Store</label>
							<select
								className="w-full mt-1 p-2 border rounded-md border-green-300 focus:outline-none focus:ring-2 focus:ring-green-500"
								value={filters.store}
								onChange={(e) =>
									setFilters((prev) => ({
										...prev,
										store: e.target.value,
									}))
								}
							>
								<option value="All Stores">All Stores</option>
								{stores.map((store) => (
									<option
										key={store.store_id}
										value={store.store_id}
									>
										{store.name}
										{store.address && ` - ${store.address}`}
									</option>
								))}
							</select>
						</div>
						<div>
							<label className="text-sm font-medium">
								Category
							</label>
							<select
								className="w-full mt-1 p-2 border rounded-md border-green-300 focus:outline-none focus:ring-2 focus:ring-green-500"
								value={filters.category}
								onChange={(e) =>
									setFilters((prev) => ({
										...prev,
										category: e.target.value,
									}))
								}
							>
								<option>All Categories</option>
								{categories.map((category) => (
									<option key={category.category_id}>
										{category.name}
									</option>
								))}
							</select>
						</div>
					</div>
				</CardContent>
				<CardFooter className="flex justify-end gap-2">
					<Button onClick={handleReset}>Reset</Button>
					<Button onClick={handleApplyFilters}>Apply Filters</Button>
				</CardFooter>
			</Card>
		</div>
	);
}
