interface ResultsHeaderProps {
	categoryName: string;
	storeName: string;
	productCount: number;
}

export default function ResultsHeader({
	categoryName,
	storeName,
	productCount,
}: ResultsHeaderProps) {
	return (
		<div className="mt-8 mb-4">
			<h2 className="text-2xl font-bold text-green-800">
				{categoryName}
				<span className="text-lg text-green-600"> at {storeName}</span>
			</h2>
			<p className="text-gray-600 mt-1">{productCount} items available</p>
		</div>
	);
}
