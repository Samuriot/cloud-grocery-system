import { Card, CardAction, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "../ui/card";
import { Button } from "../ui/button";
import { useState } from "react";

interface Filters {
    category: string;
}

interface FiltersModalProps {
    isOpen: boolean;
    onClose: () => void;
    categories: string[];
    onApplyFilters: (filters: Filters) => void;
    initialFilters?: Filters;
}

export default function FiltersModal({ isOpen, onClose, categories, onApplyFilters, initialFilters }: FiltersModalProps) {

    const [filters, setFilters] = useState<Filters>(() => ({
        category: initialFilters?.category || 'All Categories',
    }));

    const handleCancel = () => {
        // Reset to initial filters on cancel
        setFilters({
            category: initialFilters?.category || 'All Categories',
        });
        onClose();
    };

    const handleReset = () => {
        // Reset all filters to defaults and apply them
        const resetFilters = {
            category: 'All Categories',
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
                    <CardDescription>Customize your search filters</CardDescription>
                    <CardAction>
                        <Button size="icon" onClick={handleCancel}>
                            ✕
                        </Button>
                    </CardAction>
                </CardHeader>
                <CardContent>
                    <div className="space-y-4">
                        <div>
                            <label className="text-sm font-medium">Category</label>
                            <select
                                className="w-full mt-1 p-2 border rounded-md"
                                value={filters.category}
                                onChange={(e) => setFilters(prev => ({ ...prev, category: e.target.value }))}
                            >
                                <option>All Categories</option>
                                {categories.map((category) => (
                                    <option key={category}>{category}</option>
                                ))}
                            </select>
                        </div>
                    </div>
                </CardContent>
                <CardFooter className="flex justify-end gap-2">
                    <Button onClick={handleReset}>
                        Reset
                    </Button>
                    <Button onClick={handleApplyFilters}>
                        Apply Filters
                    </Button>
                </CardFooter>
            </Card>
        </div>
    );
}
