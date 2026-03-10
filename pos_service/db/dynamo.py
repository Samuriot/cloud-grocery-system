import boto3
import uuid
from boto3.dynamodb.conditions import Key, Attr
from datetime import datetime
from decimal import Decimal
from typing import Optional, List, Dict, Any

class DynamoClient:
    """Singleton DynamoDB client for POS service"""
    _instance = None
    
    def __new__(cls):
        if cls._instance is None:
            cls._instance = super(DynamoClient, cls).__new__(cls)
            cls._instance._initialized = False
        return cls._instance
    
    def __init__(self):
        if self._initialized:
            return
            
        self.client = boto3.resource("dynamodb")
        self.store_table = self.client.Table("Stores")
        self.product_table = self.client.Table("Products")
        self.inventory_table = self.client.Table("Inventory")
        self.sales_table = self.client.Table("Sales")
        self.category_table = self.client.Table("Categories")
        self.transactions_table = self.client.Table("Transactions")
        self._initialized = True
    
    def get_inventory(self, store_id: str, product_id: str) -> Optional[Dict[str, Any]]:
        """Get inventory item for a specific store and product"""
        try:
            response = self.inventory_table.get_item(
                Key={
                    'StoreID': store_id,
                    'ProductID': product_id
                }
            )
            return response.get('Item')
        except Exception as e:
            print(f"Error getting inventory: {str(e)}")
            return None

    def get_product(self, product_id: str) -> Optional[Dict[str, Any]]:
        """Get product details by product ID"""
        try:
            response = self.product_table.get_item(
                Key={
                    'ProductID': product_id
                }
            )
            return response.get('Item')
        except Exception as e:
            print(f"Error getting product: {str(e)}")
            return None

    def get_store_sales(self, store_id: str) -> List[Dict[str, Any]]:
        """Query all sales for a specific store using GSI"""
        try:
            response = self.sales_table.query(
                IndexName='StoreID-index',
                KeyConditionExpression=Key('StoreID').eq(store_id)
            )
            return response.get('Items', [])
        except Exception as e:
            print(f"Error getting store sales: {str(e)}")
            return []
    
    def deduct_inventory(self, store_id: str, product_id: str, quantity: int) -> Dict[str, Any]:
        """
        Deduct a quantity from a product's inventory at a specific store.
        Returns dict with success status and new quantity or error message.
        """
        if quantity <= 0:
            return {'success': False, 'error': 'Quantity must be positive'}
            
        try:
            response = self.inventory_table.update_item(
                Key={
                    'StoreID': store_id,
                    'ProductID': product_id
                },
                UpdateExpression='SET Quantity = Quantity - :qty, LastUpdated = :timestamp',
                ConditionExpression='attribute_exists(StoreID) AND Quantity >= :qty',
                ExpressionAttributeValues={
                    ':qty': quantity,
                    ':timestamp': int(datetime.now().timestamp())
                },
                ReturnValues='UPDATED_NEW'
            )
            return {
                'success': True,
                'new_quantity': int(response['Attributes']['Quantity'])
            }
        except self.client.meta.client.exceptions.ConditionalCheckFailedException:
            return {
                'success': False,
                'error': 'Insufficient quantity or item not found'
            }
        except Exception as e:
            return {
                'success': False,
                'error': str(e)
            }
    
    def record_transaction(self, store_id: str, product_id: str,
                           product_name: str, quantity: int,
                           unit_price: float, revenue: float,
                           category_ids: list) -> bool:
        """Record a sales transaction for reporting."""
        try:
            tx_id = str(uuid.uuid4())
            timestamp = int(datetime.now().timestamp())
            self.transactions_table.put_item(Item={
                'TransactionID': tx_id,
                'StoreID': store_id,
                'ProductID': product_id,
                'ProductName': product_name,
                'Quantity': quantity,
                'UnitPrice': Decimal(str(round(unit_price, 2))),
                'Revenue': Decimal(str(round(revenue, 2))),
                'CategoryIDs': category_ids if category_ids else [],
                'Timestamp': timestamp,
            })
            return True
        except Exception as e:
            print(f"Error recording transaction: {str(e)}")
            return False

    def deduct_inventory_batch(self, store_id: str, items: List[Dict[str, Any]]) -> Dict[str, Any]:
        """
        Deduct quantities from multiple products.
        items: list of dicts with 'product_id' and 'quantity' keys
        Example: [{'product_id': 'prod-1', 'quantity': 2}, {'product_id': 'prod-2', 'quantity': 5}]
        
        Returns dict with success status and update info or error details.
        """
        if not items or len(items) == 0:
            return {'success': False, 'error': 'No items provided'}
        
        if len(items) > 100:
            return {'success': False, 'error': 'Too many items (max 100 per transaction)'}
        
        # Validate all items have positive quantities
        for item in items:
            if item.get('quantity', 0) <= 0:
                return {'success': False, 'error': f"Invalid quantity for product {item.get('product_id')}"}
        
        # Deduct each item sequentially
        failed_items = []
        timestamp = int(datetime.now().timestamp())
        
        for item in items:
            product_id = item['product_id']
            quantity = item['quantity']
            
            try:
                response = self.inventory_table.update_item(
                    Key={
                        'StoreID': store_id,
                        'ProductID': product_id
                    },
                    UpdateExpression='SET Quantity = Quantity - :qty, LastUpdated = :timestamp',
                    ConditionExpression='attribute_exists(StoreID) AND Quantity >= :qty',
                    ExpressionAttributeValues={
                        ':qty': quantity,
                        ':timestamp': timestamp
                    },
                    ReturnValues='UPDATED_NEW'
                )
            except self.client.meta.client.exceptions.ConditionalCheckFailedException:
                failed_items.append(product_id)
            except Exception as e:
                return {
                    'success': False,
                    'error': str(e)
                }
        
        # If any items failed, return error
        if failed_items:
            return {
                'success': False,
                'error': 'Transaction failed: insufficient quantity for one or more items',
                'failed_items': failed_items
            }
        
        return {
            'success': True,
            'items_updated': len(items)
        }
    

