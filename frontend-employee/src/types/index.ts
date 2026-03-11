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

export type Category = {
	category_id: string;
	name: string;
	parent_category?: string;
};

export type ReportSchedule = {
	schedule_id: string;
	name: string;
	lookback_window: string;
	frequency: string;
	filter_type: string;
	filter_value: string;
	status: string;
	created_at: number;
	last_run_at: number;
};

export type Report = {
	schedule_id: string;
	report_id: string;
	s3_key: string;
	generated_at: number;
	lookback_start: number;
	lookback_end: number;
	record_count: number;
};
