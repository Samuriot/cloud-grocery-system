import { Card, CardAction, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "../ui/card";
import { Button } from "../ui/button";

interface FiltersModalProps {
    isOpen: boolean;
    onClose: () => void;
    categories: string[];
}

export default function FiltersModal({ isOpen, onClose, categories }: FiltersModalProps) {
	if (!isOpen) return null;

	return (
		<div
			className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50"
			onClick={onClose}
		>
			<Card
				className="w-full max-w-md mx-4"
				onClick={(e) => e.stopPropagation()}
			>
				<CardHeader>
					<CardTitle>Filters</CardTitle>
					<CardDescription>Customize your search filters</CardDescription>
					<CardAction>
						<Button size="icon" onClick={onClose}>
							✕
						</Button>
					</CardAction>
				</CardHeader>
				<CardContent>
					<div className="space-y-4">
						<div>
							<label className="text-sm font-medium">Category</label>
							<select className="w-full mt-1 p-2 border rounded-md">
								<option>All Categories</option>
								{categories.map((category) => (
									<option key={category}>{category}</option>
								))}
							</select>
						</div>
					</div>
				</CardContent>
				<CardFooter className="flex justify-end gap-2">
					<Button onClick={onClose}>
						Cancel
					</Button>
					<Button onClick={onClose}>
						Apply Filters
					</Button>
				</CardFooter>
			</Card>
		</div>
	);
}
