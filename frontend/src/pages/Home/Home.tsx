import ProductEntity from "@/components/ProductEntity/ProductEntity";
import {useState, useEffect, useMemo} from "react";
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

type Filters = {
  category: string;
};

export default function Home() {
  const [products, setProducts] = useState<Product[]>([]);
  const [categories, setCategories] = useState<string[]>([]);
  const [currentFilters, setCurrentFilters] = useState<Filters>({
    category: 'All Categories',
  });

  const BACKEND_URL = import.meta.env.VITE_BACKEND_URL || "http://localhost:3000";

  useEffect(() => {
    axios.get(`${BACKEND_URL}/api/products`)
      .then(response => {
        setProducts(response.data);
        console.log("Products: ", response.data);
      })
      .catch(error => {
        console.error("Product Error: ", error);
      });
    axios.get(`${BACKEND_URL}/api/categories`)
      .then(response => {
        const categoryNames = response.data.map((cat: { name: string }) => cat.name);
        setCategories(categoryNames);
        console.log("Categories: ", categoryNames);
      })
      .catch(error => {
        console.error("Category Error: ", error);
      });
  }, []);

  // Filter products based on current filters
  const filteredProducts = useMemo(() => {
    return products.filter(product => {
      // Category filter
      if (currentFilters.category !== 'All Categories') {
        const productCategories = product.categories?.map(cat => cat.name) || [];
        if (!productCategories.includes(currentFilters.category)) {
          return false;
        }
      }
      
      return true;
    });
  }, [products, currentFilters]);

  const handleApplyFilters = (filters: Filters) => {
    setCurrentFilters(filters);
  };

  return (
    <main className="max-w-7xl mx-auto px-4 py-6">
      <SearchBar
        categories={categories}
        onApplyFilters={handleApplyFilters}
        currentFilters={currentFilters}
      />
      <div className="grid gap-6 grid-cols-1 md:grid-cols-2 lg:grid-cols-3 items-stretch">
        {filteredProducts.map((p) => (
          <ProductEntity key={p.id} product={p} />
        ))}
      </div>
    </main>
  );
}