import { Badge } from "./ui/badge";
import {
	ItemFooter,
	ItemHeader,
	ItemMedia,
	ItemTitle,
} from "./ui/item";

interface Product {
	product_id: string;
	name: string;
	description?: string;
	price?: number;
	image_url?: string;
	category_ids?: string[];
}

interface ProductEntityProps {
	product: Product;
	inStock?: boolean;
	quantity?: number;
	showingSpecificStore?: boolean;
	categoryMap?: Map<string, string>;
	originalPrice?: number;
	salePercent?: number;
}

export default function ProductEntity({
	product,
	inStock = true,
	quantity = 0,
	showingSpecificStore = false,
	categoryMap = new Map(),
	originalPrice,
	salePercent,
}: ProductEntityProps) {
	const priceDisplay =
		product.price != null ? `$${product.price.toFixed(2)}` : "—";
	const originalPriceDisplay =
		originalPrice != null ? `$${originalPrice.toFixed(2)}` : "—";

	return (
		<div
			className={`bg-white rounded-lg overflow-hidden shadow-md hover:shadow-xl transition-all duration-300 flex flex-col border ${
				inStock && showingSpecificStore
					? "border-green-100 hover:scale-105"
					: "border-gray-200"
			} ${!inStock && showingSpecificStore ? "opacity-60" : ""}`}
		>
			{/* Image Container */}
			<div className="bg-linear-to-br from-green-50 to-yellow-50 h-48 overflow-hidden flex items-center justify-center border-b-2 border-green-100 relative">
				{product.image_url ? (
					<ItemMedia variant="image">
						<img
							src={product.image_url}
							alt={product.name}
							className={`h-full w-full object-cover ${
								inStock || !showingSpecificStore
									? "hover:scale-110"
									: ""
							} transition-transform duration-300`}
						/>
					</ItemMedia>
				) : (
					<div className="flex flex-col items-center justify-center text-gray-400">
						<svg
							className="w-16 h-16 mb-2"
							fill="none"
							stroke="currentColor"
							viewBox="0 0 24 24"
						>
							<path
								strokeLinecap="round"
								strokeLinejoin="round"
								strokeWidth={2}
								d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z"
							/>
						</svg>
						<span className="text-sm">No image available</span>
					</div>
				)}
				{/* Out of Stock Badge */}
				{!inStock && showingSpecificStore && (
					<div className="absolute inset-0 bg-black/40 flex items-center justify-center">
						<div className="bg-red-600 text-white px-4 py-2 rounded-lg font-bold text-center">
							Out of Stock
						</div>
					</div>
				)}
			</div>

			{/* Content Container */}
			<div className="flex flex-col grow p-4">
				{/* Product Header */}
				<ItemHeader className="mb-2">
					<h3 className="text-lg font-bold text-green-800 line-clamp-2">
						{product.name}
					</h3>
				</ItemHeader>

				{/* Price Badge */}
				<div className="mb-3 py-2 px-3 bg-yellow-50 border-l-4 border-yellow-500 rounded">
					{salePercent ? (
						<div>
							<div className="flex items-center gap-2">
								<ItemTitle className="text-2xl font-bold text-green-700">
									{priceDisplay}
								</ItemTitle>
								<span className="bg-red-500 text-white text-xs font-bold px-2 py-1 rounded">
									{Math.round(salePercent)}% OFF
								</span>
							</div>
							<div className="text-sm text-gray-500 line-through">
								{originalPriceDisplay}
							</div>
						</div>
					) : (
						<ItemTitle className="text-2xl font-bold text-green-700">
							{priceDisplay}
						</ItemTitle>
					)}
				</div>

				{/* Description */}
				<div className="mb-4 text-sm text-gray-600">
					{product.description || "No description"}
				</div>

				{/* Stock Status */}
				{showingSpecificStore && (
					<div className="mb-3 text-xs">
						{inStock ? (
							<div className="text-green-600 font-semibold">
								In Stock ({quantity} available)
							</div>
						) : (
							<div className="text-red-600 font-semibold">
								Out of Stock
							</div>
						)}
					</div>
				)}

				{/* Categories */}
				<ItemFooter className="mt-auto">
					<div className="flex flex-wrap gap-2">
						{product.category_ids &&
						product.category_ids.length > 0 ? (
							product.category_ids.map((catId, i) => {
								const categoryName =
									categoryMap.get(catId) || catId;
								return (
									<Badge
										key={i}
										className="bg-green-100 text-green-800 hover:bg-green-200 text-xs font-semibold"
									>
										{categoryName}
									</Badge>
								);
							})
						) : (
							<Badge className="bg-gray-100 text-gray-600 text-xs">
								Uncategorized
							</Badge>
						)}
					</div>
				</ItemFooter>
			</div>
		</div>
	);
}
