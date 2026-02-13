#!/usr/bin/env python3
"""
POS Service API Client - Uses real seed data from backend/scripts/seed-dynamodb.go
Makes actual successful requests to demonstrate all API endpoints.
"""

import json
import subprocess
import requests
import sys
from typing import Dict, Any


# Test data matching seed-dynamodb.go
TEST_DATA = {
    "stores": [
        {"id": "store-001", "name": "Seattle Fresh Market"},
        {"id": "store-002", "name": "Bellevue Premium Grocery"},
    ],
    "products": [
        {"id": "prod-001", "name": "Organic Spinach", "price": 3.99},
        {"id": "prod-002", "name": "Heirloom Tomatoes", "price": 5.49},
        {"id": "prod-003", "name": "Bananas", "price": 0.59},
        {"id": "prod-004", "name": "Greek Yogurt", "price": 6.99},
        {"id": "prod-005", "name": "Organic Milk (1L)", "price": 4.49},
        {"id": "prod-006", "name": "Cheddar Cheese", "price": 7.99},
        {"id": "prod-007", "name": "Atlantic Salmon Fillet", "price": 12.99},
        {"id": "prod-008", "name": "Ground Beef (1lb)", "price": 8.99},
        {"id": "prod-009", "name": "Sourdough Bread", "price": 4.99},
        {"id": "prod-010", "name": "Croissants (Pack of 4)", "price": 6.49},
    ],
    "inventory": {
        "store-001": {
            "prod-001": 45,
            "prod-002": 32,
            "prod-003": 120,
            "prod-004": 28,
            "prod-005": 50,
        },
        "store-002": {
            "prod-001": 60,
            "prod-002": 48,
            "prod-003": 150,
            "prod-004": 35,
            "prod-005": 65,
        },
    },
}


def get_terraform_output(output_name: str) -> str:
    """Get a Terraform output value"""
    try:
        result = subprocess.run(
            ["terraform", "output", "-raw", output_name],
            cwd="../infrastructure",
            capture_output=True,
            text=True,
            check=True
        )
        return result.stdout.strip()
    except subprocess.CalledProcessError as e:
        print(f"Error getting Terraform output '{output_name}': {e.stderr}")
        sys.exit(1)


def get_api_key_value(api_key_id: str, region: str = "us-east-1") -> str:
    """Fetch the API Gateway key value via AWS CLI (requires valid AWS creds)."""
    try:
        result = subprocess.run(
            [
                "aws",
                "apigateway",
                "get-api-key",
                "--api-key",
                api_key_id,
                "--include-value",
                "--region",
                region,
                "--query",
                "value",
                "--output",
                "text",
            ],
            capture_output=True,
            text=True,
            check=True,
        )
        value = result.stdout.strip()
        if not value:
            raise RuntimeError("API key value was empty; check AWS credentials and key state.")
        return value
    except subprocess.CalledProcessError as e:
        print(f"Error fetching API key value: {e.stderr or e.stdout}")
        sys.exit(1)


def print_request(method: str, endpoint: str, params: Dict = None, body: Dict = None):
    """Print request details"""
    print(f"\n{'='*70}")
    print(f"REQUEST: {method} {endpoint}")
    if params:
        print(f"Query Params: {json.dumps(params, indent=2)}")
    if body:
        print(f"Body: {json.dumps(body, indent=2)}")


def print_response(response: requests.Response):
    """Print response details"""
    print(f"Status Code: {response.status_code}")
    try:
        print(f"Response: {json.dumps(response.json(), indent=2)}")
    except:
        print(f"Response: {response.text}")


def test_health(api_endpoint: str, session: requests.Session):
    """Test GET /health endpoint (2 requests)"""
    print("\n" + "="*70)
    print("ENDPOINT: GET /health")
    print("="*70)
    
    # Test 1 - First health check
    print_request("GET", "/health")
    response = session.get(f"{api_endpoint}/health")
    print_response(response)
    assert response.status_code == 200, "Health check failed"
    
    # Test 2 - Second health check
    print_request("GET", "/health")
    response = session.get(f"{api_endpoint}/health")
    print_response(response)
    assert response.status_code == 200, "Health check failed"
    
    print("\n✓ Health endpoint tests passed")


def test_inventory_check(api_endpoint: str, session: requests.Session):
    """Test GET /inventory/check endpoint (2 requests)"""
    print("\n" + "="*70)
    print("ENDPOINT: GET /inventory/check")
    print("="*70)
    
    # Test 1 - Check Spinach at Seattle store (45 units available)
    params1 = {
        "store_id": "store-001",
        "product_id": "prod-001",
        "min_qty": 30
    }
    print_request("GET", "/inventory/check", params=params1)
    response = session.get(f"{api_endpoint}/inventory/check", params=params1)
    print_response(response)
    assert response.status_code == 200, f"Expected 200, got {response.status_code}"
    data = response.json()
    assert data["meets_requirement"] == True, "Should have sufficient quantity"
    
    # Test 2 - Check Tomatoes at Bellevue store (48 units available)
    params2 = {
        "store_id": "store-002",
        "product_id": "prod-002",
        "min_qty": 40
    }
    print_request("GET", "/inventory/check", params=params2)
    response = session.get(f"{api_endpoint}/inventory/check", params=params2)
    print_response(response)
    assert response.status_code == 200, f"Expected 200, got {response.status_code}"
    data = response.json()
    assert data["meets_requirement"] == True, "Should have sufficient quantity"
    
    print("\n✓ Inventory check endpoint tests passed")


def test_pricing(api_endpoint: str, session: requests.Session):
    """Test GET /pricing endpoint (2 requests)"""
    print("\n" + "="*70)
    print("ENDPOINT: GET /pricing")
    print("="*70)
    
    # Test 1 - Get pricing for Spinach at Seattle (20% sale)
    params1 = {
        "store_id": "store-001",
        "product_id": "prod-001"
    }
    print_request("GET", "/pricing", params=params1)
    response = session.get(f"{api_endpoint}/pricing", params=params1)
    print_response(response)
    assert response.status_code == 200, f"Expected 200, got {response.status_code}"
    data = response.json()
    assert data["product_id"] == "prod-001", "Wrong product"
    assert data["base_price"] == 3.99, "Wrong base price"
    
    # Test 2 - Get pricing for Salmon at Bellevue (30% sale)
    params2 = {
        "store_id": "store-002",
        "product_id": "prod-007"
    }
    print_request("GET", "/pricing", params=params2)
    response = session.get(f"{api_endpoint}/pricing", params=params2)
    print_response(response)
    assert response.status_code == 200, f"Expected 200, got {response.status_code}"
    data = response.json()
    assert data["product_id"] == "prod-007", "Wrong product"
    assert data["base_price"] == 12.99, "Wrong base price"
    
    print("\n✓ Pricing endpoint tests passed")


def test_inventory_deduct(api_endpoint: str, session: requests.Session):
    """Test POST /inventory/deduct endpoint (2 requests)"""
    print("\n" + "="*70)
    print("ENDPOINT: POST /inventory/deduct")
    print("="*70)
    
    # Test 1 - Deduct 5 units of Bananas from Seattle (has 120)
    params1 = {
        "store_id": "store-001",
        "product_id": "prod-003",
        "quantity": 5
    }
    print_request("POST", "/inventory/deduct", params=params1)
    response = session.post(f"{api_endpoint}/inventory/deduct", params=params1)
    print_response(response)
    assert response.status_code == 200, f"Expected 200, got {response.status_code}"
    data = response.json()
    assert data["product_id"] == "prod-003", "Wrong product"
    
    # Test 2 - Deduct 2 units of Milk from Bellevue (has 65)
    params2 = {
        "store_id": "store-002",
        "product_id": "prod-005",
        "quantity": 2
    }
    print_request("POST", "/inventory/deduct", params=params2)
    response = session.post(f"{api_endpoint}/inventory/deduct", params=params2)
    print_response(response)
    assert response.status_code == 200, f"Expected 200, got {response.status_code}"
    data = response.json()
    assert data["product_id"] == "prod-005", "Wrong product"
    
    print("\n✓ Inventory deduct endpoint tests passed")


def test_checkout(api_endpoint: str, session: requests.Session):
    """Test POST /checkout endpoint (2 requests)"""
    print("\n" + "="*70)
    print("ENDPOINT: POST /checkout")
    print("="*70)
    
    # Test 1 - Single item checkout at Seattle
    body1 = {
        "store_id": "store-001",
        "cart_items": [
            {"product_id": "prod-002", "quantity": 3}  # Heirloom Tomatoes
        ]
    }
    print_request("POST", "/checkout", body=body1)
    response = session.post(
        f"{api_endpoint}/checkout",
        json=body1,
        headers={"Content-Type": "application/json"}
    )
    print_response(response)
    assert response.status_code == 200, f"Expected 200, got {response.status_code}"
    data = response.json()
    assert data["store_id"] == "store-001", "Wrong store"
    
    # Test 2 - Multiple item checkout at Bellevue
    body2 = {
        "store_id": "store-002",
        "cart_items": [
            {"product_id": "prod-001", "quantity": 2},  # Spinach
            {"product_id": "prod-004", "quantity": 1}   # Greek Yogurt
        ]
    }
    print_request("POST", "/checkout", body=body2)
    response = session.post(
        f"{api_endpoint}/checkout",
        json=body2,
        headers={"Content-Type": "application/json"}
    )
    print_response(response)
    assert response.status_code == 200, f"Expected 200, got {response.status_code}"
    data = response.json()
    assert data["store_id"] == "store-002", "Wrong store"
    assert data["items_updated"] == 2, "Should have updated 2 items"
    
    print("\n✓ Checkout endpoint tests passed")


def main():
    
    # Get API endpoint from Terraform outputs
    print("\nFetching API endpoint from Terraform...")
    api_endpoint = get_terraform_output("pos_api_endpoint")
    print(f"API Endpoint: {api_endpoint}")

    # Get API key ID and value
    print("Fetching API key from Terraform and AWS...")
    api_key_id = get_terraform_output("pos_api_key_id")
    api_key_value = get_api_key_value(api_key_id)
    print("API key retrieved successfully")

    # Shared session with API key header
    session = requests.Session()
    session.headers.update({"x-api-key": api_key_value})

    try:
        # Test each endpoint
        test_health(api_endpoint, session)
        test_inventory_check(api_endpoint, session)
        test_pricing(api_endpoint, session)
        test_inventory_deduct(api_endpoint, session)
        test_checkout(api_endpoint, session)
        
        print("="*70)
        print(f"\nAPI Endpoint: {api_endpoint}")
        print("All 10 requests (2 per endpoint) completed successfully.")
        print("\nEndpoints tested:")
        print("  ✓ GET /health (2 requests)")
        print("  ✓ GET /inventory/check (2 requests)")
        print("  ✓ GET /pricing (2 requests)")
        print("  ✓ POST /inventory/deduct (2 requests)")
        print("  ✓ POST /checkout (2 requests)")
        print("\n")
        
    except AssertionError as e:
        print(f"\n✗ Test failed: {e}")
        sys.exit(1)
    except Exception as e:
        print(f"\n✗ Unexpected error: {e}")
        sys.exit(1)


if __name__ == "__main__":
    main()
