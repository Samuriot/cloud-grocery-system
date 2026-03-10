from fastapi import FastAPI, HTTPException, Query, Body
from mangum import Mangum
from datetime import datetime
from pydantic import BaseModel, Field, validator
from typing import List, Optional
from db.dynamo import DynamoClient

# Initialize singleton DB client
db_client = DynamoClient()

# Pydantic models for request validation
class CartItem(BaseModel):
    product_id: str = Field(..., min_length=1)
    quantity: int = Field(..., gt=0)

class CheckoutRequest(BaseModel):
    store_id: str = Field(..., min_length=1)
    cart_items: List[CartItem] = Field(..., min_items=1, max_items=100)

class PriceResponse(BaseModel):
    product_id: str
    store_id: str
    name: str
    base_price: float
    sale_percent: Optional[float]
    final_price: float
    quantity: int
    available: bool
    on_sale: bool
    sale_id: Optional[str]

class InventoryCheckResponse(BaseModel):
    store_id: str
    product_id: str
    quantity: int
    meets_requirement: bool

# Helper functions
def check_sale_applies(sale: dict, product_id: str, product_line: str) -> bool:
    """Check if a sale applies to a specific product"""
    # Check if product ID is in sale's product list
    if 'ProductIDs' in sale and product_id in sale['ProductIDs']:
        return True
    
    # Check if product line matches
    if 'ProductLine' in sale and sale.get('ProductLine') and product_line:
        if sale['ProductLine'].lower() == product_line.lower():
            return True
    
    return False

def calculate_price_with_sales(product: dict, store_id: str, product_id: str) -> dict:
    """Calculate final price with any applicable sales"""
    base_price = float(product['Price'])
    product_line = product.get('ProductLine', '')
    store_sales = db_client.get_store_sales(store_id)
    current_time = int(datetime.now().timestamp())
    
    # Initialize variables for sale tracking
    best_discount = 0.0
    active_sale = None
    
    # Find best applicable sale
    for sale in store_sales:
        # Check if sale is currently active (within date range)
        start_date = int(sale.get('StartDate', 0))
        end_date = int(sale.get('EndDate', 0))
        
        if start_date <= current_time <= end_date:
            # Check if sale applies to this product
            if check_sale_applies(sale, product_id, product_line):
                sale_percent = float(sale['SalePercent'])
                # Keep track of best  discount
                if sale_percent > best_discount:
                    best_discount = sale_percent
                    active_sale = sale
    
    # Calculate final price
    if best_discount > 0:
        discount_amount = base_price * (best_discount / 100)
        final_price = base_price - discount_amount
    else:
        final_price = base_price
    
    return {
        'base_price': base_price,
        'sale_percent': best_discount if best_discount > 0 else None,
        'final_price': round(final_price, 2),
        'on_sale': best_discount > 0,
        'sale_id': active_sale['SalesID'] if active_sale else None
    }

# FastAPI app
app = FastAPI(title="POS Service", version="1.0.0")

@app.get("/health")
def health():
    """Health check endpoint"""
    return {"status": "healthy", "service": "pos-service"}

@app.get("/inventory/check", response_model=InventoryCheckResponse)
def check_inventory(
    store_id: str = Query(..., min_length=1),
    product_id: str = Query(..., min_length=1),
    min_qty: int = Query(..., ge=0)
):
    """Check if a store has minimum quantity of a product"""
    inventory = db_client.get_inventory(store_id, product_id)
    
    if inventory is None:
        raise HTTPException(
            status_code=404,
            detail=f"Product {product_id} not found at store {store_id}"
        )
    
    current_qty = int(inventory.get('Quantity', 0))
    
    return {
        "store_id": store_id,
        "product_id": product_id,
        "quantity": current_qty,
        "meets_requirement": current_qty >= min_qty
    }

@app.get("/pricing", response_model=PriceResponse)
def get_pricing(
    store_id: str = Query(..., min_length=1),
    product_id: str = Query(..., min_length=1)
):
    """Get product price at a specific store with any applicable sales"""
    # Check inventory first
    inventory = db_client.get_inventory(store_id, product_id)
    if inventory is None:
        raise HTTPException(
            status_code=404,
            detail=f"Product {product_id} not available at store {store_id}"
        )
    
    # Get product details
    product = db_client.get_product(product_id)
    if product is None:
        raise HTTPException(
            status_code=404,
            detail=f"Product {product_id} not found"
        )
    
    # Calculate price with sales
    price_info = calculate_price_with_sales(product, store_id, product_id)
    
    quantity = int(inventory.get('Quantity', 0))
    
    return {
        'product_id': product_id,
        'store_id': store_id,
        'name': product['Name'],
        'base_price': price_info['base_price'],
        'sale_percent': price_info['sale_percent'],
        'final_price': price_info['final_price'],
        'quantity': quantity,
        'available': quantity > 0,
        'on_sale': price_info['on_sale'],
        'sale_id': price_info['sale_id']
    }

@app.post("/inventory/deduct")
def deduct_inventory(
    store_id: str = Query(..., min_length=1),
    product_id: str = Query(..., min_length=1),
    quantity: int = Query(..., gt=0)
):
    """Deduct quantity from a single product's inventory"""
    # Look up product for pricing and transaction recording
    product = db_client.get_product(product_id)
    price_info = None
    if product:
        price_info = calculate_price_with_sales(product, store_id, product_id)

    result = db_client.deduct_inventory(store_id, product_id, quantity)
    
    if not result['success']:
        raise HTTPException(
            status_code=400,
            detail=result['error']
        )
    
    # Record the transaction for reporting
    if product and price_info:
        unit_price = price_info['final_price']
        revenue = unit_price * quantity
        db_client.record_transaction(
            store_id=store_id,
            product_id=product_id,
            product_name=product['Name'],
            quantity=quantity,
            unit_price=unit_price,
            revenue=revenue,
            category_ids=product.get('CategoryIDs', []),
        )

    return {
        "message": "Inventory updated successfully",
        "product_id": product_id,
        "new_quantity": result['new_quantity']
    }

@app.post("/checkout")
def checkout(request: CheckoutRequest = Body(...)):
    """Process checkout by deducting multiple items from inventory atomically"""
    # Pre-fetch product info for transaction recording
    product_cache = {}
    for cart_item in request.cart_items:
        product = db_client.get_product(cart_item.product_id)
        if product:
            price_info = calculate_price_with_sales(product, request.store_id, cart_item.product_id)
            product_cache[cart_item.product_id] = (product, price_info)

    # Convert Pydantic models to dicts for DB layer
    items = [item.dict() for item in request.cart_items]
    
    result = db_client.deduct_inventory_batch(request.store_id, items)
    
    if not result['success']:
        raise HTTPException(
            status_code=400,
            detail={
                "message": result['error'],
                "failed_items": result.get('failed_items', [])
            }
        )
    
    # Record transactions for each item
    for cart_item in request.cart_items:
        if cart_item.product_id in product_cache:
            product, price_info = product_cache[cart_item.product_id]
            unit_price = price_info['final_price']
            revenue = unit_price * cart_item.quantity
            db_client.record_transaction(
                store_id=request.store_id,
                product_id=cart_item.product_id,
                product_name=product['Name'],
                quantity=cart_item.quantity,
                unit_price=unit_price,
                revenue=revenue,
                category_ids=product.get('CategoryIDs', []),
            )

    return {
        "message": "Checkout successful",
        "items_updated": result['items_updated'],
        "store_id": request.store_id
    }

# Lambda handler
handler = Mangum(app)