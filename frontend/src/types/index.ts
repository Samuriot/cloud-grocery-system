export type Product = {
	product_id: string;
	name: string;
	description?: string;
	price?: number;
	image_url?: string;
	category_ids?: string[];
};

export type Store = {
	store_id: string;
	name: string;
	address?: string;
};

export type Category = {
	category_id: string;
	name: string;
};

export type Inventory = {
	store_id: string;
	product_id: string;
	quantity: number;
	last_updated: number;
};

export type Sale = {
	sale_id: string;
	sale_percent: number;
	product_ids: string[];
	product_line: string;
	start_date: number;
	end_date: number;
};

export type Filters = {
	category: string;
	store: string;
};
