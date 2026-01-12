import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from "@/components/ui/input-group";
import { SearchIcon } from "lucide-react";
import { useState } from "react";
import FiltersModal from "../FiltersModal/FiltersModal";
import { Button } from "../ui/button";


export default function SearchBar({ categories }: { categories: string[] }) {
    const [isModalOpen, setIsModalOpen] = useState(false);

    const openModal = () => setIsModalOpen(true);
    const closeModal = () => setIsModalOpen(false);

    return (
        <div className="flex items-center gap-4 mb-6">
            <InputGroup className="flex-1">
                <InputGroupInput placeholder="Search..." />
                <InputGroupAddon>
                    <SearchIcon />
                </InputGroupAddon>
                <InputGroupAddon align="inline-end">
                    <InputGroupButton variant="default" size="sm">Search</InputGroupButton>
                </InputGroupAddon>
            </InputGroup>
            <Button variant="default" size="sm" onClick={openModal}>
                Filters
            </Button>
            <FiltersModal isOpen={isModalOpen} onClose={closeModal} categories={categories} />
        </div>
    )
}