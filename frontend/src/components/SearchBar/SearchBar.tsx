import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from "@/components/ui/input-group";
import { SearchIcon } from "lucide-react";
import { useState } from "react";
import FiltersModal from "../FiltersModal/FiltersModal";
import { Button } from "../ui/button";

interface Filters {
    category: string;
    minPrice: string;
    maxPrice: string;
}

interface SearchBarProps {
    categories: string[];
    onApplyFilters: (filters: Filters) => void;
    currentFilters?: Filters;
}

export default function SearchBar({ categories, onApplyFilters, currentFilters }: SearchBarProps) {
    const [isModalOpen, setIsModalOpen] = useState(false);

    const openModal = () => setIsModalOpen(true);
    const closeModal = () => setIsModalOpen(false);

    const handleApplyFilters = (filters: Filters) => {
        onApplyFilters(filters);
    };

    return (
        <div className="mb-8">
            <div className="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 sm:gap-4 bg-gradient-to-r from-slate-50 to-slate-100 dark:from-slate-800 dark:to-slate-900 rounded-xl shadow-sm border border-slate-200 dark:border-slate-700 p-4">
                <div className="flex-1 min-w-0">
                    <InputGroup className="shadow-sm hover:shadow-md transition-shadow duration-200">
                        <InputGroupInput
                            placeholder="Search products..."
                            className="text-base placeholder:text-slate-400"
                        />
                        <InputGroupAddon>
                            <SearchIcon className="text-slate-400" />
                        </InputGroupAddon>
                        <InputGroupAddon align="inline-end">
                            <InputGroupButton
                                variant="default"
                                size="sm"
                                className="bg-blue-600 hover:bg-blue-700 text-white font-medium shadow-sm hover:shadow-md transition-all duration-200"
                            >
                                Search
                            </InputGroupButton>
                        </InputGroupAddon>
                    </InputGroup>
                </div>
                <Button
                    variant="default"
                    size="sm"
                    onClick={openModal}
                    className="shrink-0 bg-slate-700 hover:bg-slate-800 text-white border-slate-700 hover:border-slate-800 shadow-sm hover:shadow-md transition-all duration-200 font-medium"
                >
                    <svg className="w-4 h-4 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M3 4a1 1 0 011-1h16a1 1 0 011 1v2.586a1 1 0 01-.293.707l-6.414 6.414a1 1 0 00-.293.707V17l-4 4v-6.586a1 1 0 00-.293-.707L3.293 7.293A1 1 0 013 6.586V4z" />
                    </svg>
                    Filters
                </Button>
                <FiltersModal
                    isOpen={isModalOpen}
                    onClose={closeModal}
                    categories={categories}
                    onApplyFilters={handleApplyFilters}
                    initialFilters={currentFilters}
                />
            </div>
        </div>
    )
}