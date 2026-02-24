import ProductEntity from "@/components/ProductEntity";
import type { Inventory, Product, Sale } from "../types";

interface ProductGridProps {
	products: Product[];
	inventoryMap: Map<string, Inventory>;
	saleMap: Map<string, Sale>;
	categoryMap: Map<string, string>;
	isLoading?: boolean;
}

export default function ProductGrid({
	products,
	inventoryMap,
	saleMap,
	categoryMap,
	isLoading,
}: ProductGridProps) {
	if (isLoading) {
		return (
			<div className="text-center py-16">
				<p className="text-gray-500 text-lg">Loading products...</p>
			</div>
		);
	}

	if (products.length === 0) {
		return (
			<div className="text-center py-16">
				<p className="text-gray-500 text-lg">
					No products found. Try adjusting your filters!
				</p>
			</div>
		);
	}

	return (
		<div className="product-grid">
			{products.map((p) => {
				const quantity = inventoryMap.get(p.product_id)?.quantity || 0;
				const sale = saleMap.get(p.product_id);
				const discountedPrice =
					sale && p.price
						? p.price * (1 - sale.sale_percent / 100)
						: p.price;
				if (sale) {
					console.log(
						`Product ${p.product_id}: original=$${p.price}, sale=${sale.sale_percent}%, discounted=$${discountedPrice}`,
					);
				}
				return (
					<ProductEntity
						key={p.product_id}
						product={{
							...p,
							price: discountedPrice,
						}}
						originalPrice={p.price}
						salePercent={sale?.sale_percent}
						inStock={quantity > 0}
						quantity={quantity}
						showingSpecificStore={true}
						categoryMap={categoryMap}
					/>
				);
			})}
		</div>
	);
}
