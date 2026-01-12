import { Badge } from "../ui/badge";
import { Item, ItemContent, ItemDescription, ItemFooter, ItemHeader, ItemMedia, ItemTitle } from "../ui/item";

export default function ProductEntity() {
    return (
        <div className="bg-slate-200 p-4 rounded-lg max-w-sm">
            <Item>
                <ItemHeader>Frozen Broccoli</ItemHeader>
                <ItemMedia variant="image">
                    <img src="https://imgs.search.brave.com/MBmFAyi2ltKRM-BnVyb69z84XXFvJd2gnx5Ty9Srtpk/rs:fit:860:0:0:0/g:ce/aHR0cHM6Ly9jZG4u/YXBhcnRtZW50dGhl/cmFweS5pbmZvL2lt/YWdlL3VwbG9hZC9m/X2F1dG8scV9hdXRv/OmVjbyxjX2ZpbGws/Z19jZW50ZXIsd183/MzAsaF85MTMvay9h/cmNoaXZlL2E1Y2Vm/NGVmMTgxNDJjZjll/OGQ0ZTIxOWVjZmVk/MTc0Yzc1M2RhMzU" alt="Frozen Broccoli" />
                </ItemMedia>
                <ItemContent>
                    <ItemTitle>$2.99 - 1 lb bag of frozen broccoli florets.</ItemTitle>
                    <ItemDescription>Made of all natural broccoli.</ItemDescription>
                </ItemContent>
                <ItemFooter>
                    <div className="font-bold text-lg">
                        $2.99
                        <Badge>Produce</Badge>
                        <Badge>Frozen</Badge>
                        <Badge>Broccoli</Badge>
                    </div>
                </ItemFooter>
            </Item>
        </div>
    )
}