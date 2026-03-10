#!/usr/bin/env python3
"""
Restocking Script — replenishes inventory for all store/product
combinations back to their seed-data quantities using DynamoDB directly.

Usage:
    python restock.py                  # restock all items to seed quantities
    python restock.py --only-empty     # only restock items with quantity <= 0
    python restock.py --quantity 100   # set all items to a custom quantity

Flags:
    --only-empty   Only restock items whose current quantity is <= 0
    --quantity, -q Override quantity to set (default: use original seed values)
    --region       AWS region (default: read from Terraform outputs)
    --infra-dir    Path to Terraform infrastructure directory
                   (default: ../infrastructure)
"""

import argparse
import os
import subprocess
import sys
import time
from typing import Dict, List, Optional, Tuple

import boto3
from boto3.dynamodb.conditions import Key, Attr

# ---------------------------------------------------------------------------
# Seed-data quantities (mirrors backend/scripts/seed-dynamodb.go)
# ---------------------------------------------------------------------------
SEED_QUANTITIES: Dict[str, Dict[str, int]] = {
    "store-001": {
        "prod-001": 45,
        "prod-002": 32,
        "prod-003": 120,
        "prod-004": 28,
        "prod-005": 50,
        "prod-006": 35,
        "prod-007": 18,
        "prod-008": 42,
        "prod-009": 25,
        "prod-010": 30,
        "prod-011": 55,
        "prod-012": 40,
    },
    "store-002": {
        "prod-001": 60,
        "prod-002": 48,
        "prod-003": 150,
        "prod-004": 35,
        "prod-005": 65,
        "prod-006": 50,
        "prod-007": 25,
        "prod-008": 55,
        "prod-009": 40,
        "prod-010": 45,
        "prod-011": 70,
        "prod-012": 55,
    },
}


# ---------------------------------------------------------------------------
# Terraform helper
# ---------------------------------------------------------------------------
def get_terraform_output(name: str, infra_dir: str) -> str:
    """Fetch a single Terraform output value."""
    try:
        result = subprocess.run(
            ["terraform", "output", "-raw", name],
            cwd=infra_dir,
            capture_output=True,
            text=True,
            check=True,
        )
        return result.stdout.strip()
    except subprocess.CalledProcessError as e:
        print(f"Error getting Terraform output '{name}': {e.stderr}")
        sys.exit(1)


# ---------------------------------------------------------------------------
# DynamoDB operations
# ---------------------------------------------------------------------------
def get_current_inventory(table) -> List[Dict]:
    """Scan the Inventory table and return all items."""
    items = []
    response = table.scan()
    items.extend(response.get("Items", []))
    while "LastEvaluatedKey" in response:
        response = table.scan(ExclusiveStartKey=response["LastEvaluatedKey"])
        items.extend(response.get("Items", []))
    return items


def restock_item(table, store_id: str, product_id: str, quantity: int) -> bool:
    """Set the quantity of an inventory item to the given value."""
    try:
        table.update_item(
            Key={"StoreID": store_id, "ProductID": product_id},
            UpdateExpression="SET Quantity = :q, LastUpdated = :t",
            ExpressionAttributeValues={
                ":q": quantity,
                ":t": int(time.time()),
            },
        )
        return True
    except Exception as e:
        print(f"  ERROR restocking {store_id}/{product_id}: {e}")
        return False


# ---------------------------------------------------------------------------
# Main restocking logic
# ---------------------------------------------------------------------------
def run_restock(
    table,
    only_empty: bool = False,
    override_qty: Optional[int] = None,
) -> None:
    """Restock inventory items."""
    print(f"\n{'='*60}")
    print("Restocking Inventory")
    if only_empty:
        print("  Mode: only items with quantity <= 0")
    else:
        print("  Mode: all items")
    if override_qty is not None:
        print(f"  Target quantity: {override_qty}")
    else:
        print("  Target quantity: original seed values")
    print(f"{'='*60}\n")

    # Fetch current state so we can filter and report
    current_items = get_current_inventory(table)
    current_map: Dict[Tuple[str, str], int] = {
        (item["StoreID"], item["ProductID"]): int(item.get("Quantity", 0))
        for item in current_items
    }

    restocked = 0
    skipped = 0
    errors = 0

    for store_id, products in SEED_QUANTITIES.items():
        for product_id, seed_qty in products.items():
            target_qty = override_qty if override_qty is not None else seed_qty
            current_qty = current_map.get((store_id, product_id))

            # If --only-empty, skip items that still have stock
            if only_empty and current_qty is not None and current_qty > 0:
                skipped += 1
                continue

            tag = "(new)" if current_qty is None else f"(was {current_qty})"

            if restock_item(table, store_id, product_id, target_qty):
                print(
                    f"  ✓ {store_id} / {product_id}  → {target_qty}  {tag}"
                )
                restocked += 1
            else:
                errors += 1

    print(f"\n{'='*60}")
    print(f"Done.  Restocked: {restocked}  Skipped: {skipped}  Errors: {errors}")
    print(f"{'='*60}\n")


# ---------------------------------------------------------------------------
# CLI entry-point
# ---------------------------------------------------------------------------
def main():
    parser = argparse.ArgumentParser(
        description="Restock DynamoDB inventory to seed-data quantities"
    )
    parser.add_argument(
        "--only-empty",
        action="store_true",
        help="Only restock items whose current quantity is <= 0",
    )
    parser.add_argument(
        "-q", "--quantity",
        type=int,
        default=None,
        help="Override target quantity for every item (default: use seed values)",
    )
    parser.add_argument(
        "--region",
        default=None,
        help="AWS region (default: read from Terraform outputs)",
    )
    parser.add_argument(
        "--infra-dir",
        default=os.path.join(os.path.dirname(__file__), "..", "infrastructure"),
        help="Path to the Terraform infrastructure directory",
    )
    args = parser.parse_args()

    infra_dir = os.path.abspath(args.infra_dir)

    # Resolve AWS region
    region = args.region
    if not region:
        print(f"Infrastructure dir: {infra_dir}")
        print("Reading AWS region from Terraform outputs…")
        region = get_terraform_output("aws_region", infra_dir)
    print(f"  AWS region: {region}")

    # Connect to DynamoDB
    dynamodb = boto3.resource("dynamodb", region_name=region)
    inventory_table = dynamodb.Table("Inventory")

    run_restock(inventory_table, args.only_empty, args.quantity)


if __name__ == "__main__":
    main()
