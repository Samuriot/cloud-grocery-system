export type Store = {
	store_id: string;
	name: string;
	address?: string;
};

export type Product = {
	product_id: string;
	name: string;
	description?: string;
};

export type InventoryItem = {
	store_id: string;
	product_id: string;
	quantity: number;
	last_updated?: number;
};
