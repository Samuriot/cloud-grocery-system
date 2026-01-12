import ProductEntity from "@/components/ProductEntity/ProductEntity";
import {useState, useEffect} from "react";
import axios from "axios";
import SearchBar from "@/components/SearchBar/SearchBar";

type Product = {
  id: string;
  name: string;
  description?: string;
  price?: number;
  image_url?: string;
  categories?: { name: string }[];
};

export default function Home() {
  const [products, setProducts] = useState<Product[]>([]);

  useEffect(() => {
    axios.get("http://localhost:3000/api/products")
      .then(response => {
        setProducts(response.data);
        console.log("Products: ", response.data);
      })
      .catch(error => {
        console.error("Product Error: ", error);
      });
  }, []);

  return (
    <main className="max-w-7xl mx-auto p-4">
      <SearchBar />
      <div className="grid gap-6 grid-cols-1 md:grid-cols-2 lg:grid-cols-3 items-stretch">
        {products.map((p) => (
          <ProductEntity key={p.id} product={p} />
        ))}
      </div>
    </main>
  );
}