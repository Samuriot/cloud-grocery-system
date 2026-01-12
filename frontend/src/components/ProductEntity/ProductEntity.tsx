import { Badge } from "../ui/badge";
import { Item, ItemContent, ItemDescription, ItemFooter, ItemHeader, ItemMedia, ItemTitle } from "../ui/item";

type Category = { name: string };

interface Product {
  id: string;
  name: string;
  description?: string;
  price?: number;
  image_url?: string;
  categories?: Category[];
}

export default function ProductEntity({ product }: { product: Product }) {
  const priceDisplay = product.price != null ? `$${product.price.toFixed(2)}` : "—";

  return (
    <div className="bg-slate-200 p-4 rounded-lg max-w-sm">
      <Item>
        <ItemHeader>{product.name}</ItemHeader>
        {product.image_url && (
          <ItemMedia variant="image">
            <img src={product.image_url} alt={product.name} />
          </ItemMedia>
        )}
        <ItemContent>
          <ItemTitle>{priceDisplay}{product.description ? ` - ${product.description}` : ""}</ItemTitle>
          {product.description && <ItemDescription>{product.description}</ItemDescription>}
        </ItemContent>
        <ItemFooter>
          <div className="flex items-center gap-3 text-lg">
            <span className="font-bold mr-4">{priceDisplay}</span>
            <div className="flex justify-between gap-2">
              {product.categories?.map((c, i) => (
                <Badge key={i}>{c.name}</Badge>
              ))}
            </div>
          </div>
        </ItemFooter>
      </Item>
    </div>
  );
}