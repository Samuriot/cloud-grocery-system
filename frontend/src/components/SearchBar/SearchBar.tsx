import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
  InputGroupText,
  InputGroupTextarea,
} from "@/components/ui/input-group"
import { SearchIcon } from "lucide-react"
import { Button } from "../ui/button"

export default function SearchBar() {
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
            <Button variant="default" size="sm">Filters</Button>
        </div>
    )
}