#!/usr/bin/env python3
"""
Traffic Generator — simulates real-time POS traffic by calling the
inventory-deduct endpoint for random products and stores.

Usage:
    python traffic_generator.py --count 50 --rate 5

Flags:
    --count, -n   Total number of deduct calls to make (default: 20)
    --rate,  -r   Maximum calls per second (default: 2)
    --infra-dir   Path to Terraform infrastructure directory
                  (default: ../infrastructure)
"""

import argparse
import json
import os
import random
import subprocess
import sys
import time

import requests

# ---------------------------------------------------------------------------
# Seed data – mirrors backend/scripts/seed-dynamodb.go
# ---------------------------------------------------------------------------
STORES = ["store-001", "store-002"]

PRODUCTS = [
    "prod-001",  # Organic Spinach
    "prod-002",  # Heirloom Tomatoes
    "prod-003",  # Bananas
    "prod-004",  # Greek Yogurt
    "prod-005",  # Organic Milk
    "prod-006",  # Cheddar Cheese
    "prod-007",  # Atlantic Salmon Fillet
    "prod-008",  # Ground Beef
    "prod-009",  # Sourdough Bread
    "prod-010",  # Croissants
    "prod-011",  # Organic Peanut Butter
    "prod-012",  # Olive Oil
]


# ---------------------------------------------------------------------------
# Terraform / AWS helpers  (same pattern as pos_service/client.py)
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


def get_api_key_value(api_key_id: str, region: str) -> str:
    """Retrieve the actual API key string via the AWS CLI."""
    try:
        result = subprocess.run(
            [
                "aws", "apigateway", "get-api-key",
                "--api-key", api_key_id,
                "--include-value",
                "--region", region,
                "--query", "value",
                "--output", "text",
            ],
            capture_output=True,
            text=True,
            check=True,
        )
        value = result.stdout.strip()
        if not value:
            raise RuntimeError("API key value was empty")
        return value
    except subprocess.CalledProcessError as e:
        print(f"Error fetching API key value: {e.stderr or e.stdout}")
        sys.exit(1)


# ---------------------------------------------------------------------------
# Main traffic-generation logic
# ---------------------------------------------------------------------------
def run_traffic(api_endpoint: str, session: requests.Session,
                count: int, rate: float) -> None:
    """
    Fire *count* POST /inventory/deduct requests at the POS API, spacing
    them so no more than *rate* requests are sent per second.
    """
    interval = 1.0 / rate  # seconds between consecutive requests
    successes = 0
    failures = 0

    print(f"\n{'='*60}")
    print(f"Traffic Generator")
    print(f"  Endpoint : {api_endpoint}/inventory/deduct")
    print(f"  Requests : {count}")
    print(f"  Rate     : {rate} req/s  (interval {interval:.3f}s)")
    print(f"{'='*60}\n")

    for i in range(1, count + 1):
        store_id = random.choice(STORES)
        product_id = random.choice(PRODUCTS)
        quantity = random.randint(1, 3)  # small realistic deduction

        params = {
            "store_id": store_id,
            "product_id": product_id,
            "quantity": quantity,
        }

        start = time.time()
        try:
            resp = session.post(
                f"{api_endpoint}/inventory/deduct", params=params
            )
            elapsed = time.time() - start

            if resp.status_code == 200:
                data = resp.json()
                print(
                    f"[{i:>{len(str(count))}}/{count}]  "
                    f"store={store_id}  product={product_id}  qty=-{quantity}  "
                    f"remaining={data.get('new_quantity', '?')}  "
                    f"({elapsed:.3f}s)"
                )
                successes += 1
            else:
                detail = resp.text[:120]
                print(
                    f"[{i:>{len(str(count))}}/{count}]  "
                    f"store={store_id}  product={product_id}  qty=-{quantity}  "
                    f"FAILED {resp.status_code}: {detail}  ({elapsed:.3f}s)"
                )
                failures += 1
        except requests.RequestException as e:
            elapsed = time.time() - start
            print(
                f"[{i:>{len(str(count))}}/{count}]  "
                f"store={store_id}  product={product_id}  qty=-{quantity}  "
                f"ERROR: {e}  ({elapsed:.3f}s)"
            )
            failures += 1

        # Throttle — sleep enough so we don't exceed the desired rate
        sleep_time = max(0, interval - (time.time() - start))
        if sleep_time > 0 and i < count:
            time.sleep(sleep_time)

    print(f"\n{'='*60}")
    print(f"Done.  Successes: {successes}  Failures: {failures}")
    print(f"{'='*60}\n")


# ---------------------------------------------------------------------------
# CLI entry-point
# ---------------------------------------------------------------------------
def main():
    parser = argparse.ArgumentParser(
        description="Generate POS traffic by deducting random inventory"
    )
    parser.add_argument(
        "-n", "--count",
        type=int, default=20,
        help="Total number of deduct calls (default: 20)",
    )
    parser.add_argument(
        "-r", "--rate",
        type=float, default=2.0,
        help="Maximum calls per second (default: 2)",
    )
    parser.add_argument(
        "--infra-dir",
        default=os.path.join(os.path.dirname(__file__), "..", "infrastructure"),
        help="Path to the Terraform infrastructure directory",
    )
    args = parser.parse_args()

    if args.count < 1:
        print("--count must be >= 1")
        sys.exit(1)
    if args.rate <= 0:
        print("--rate must be > 0")
        sys.exit(1)

    # Resolve config from Terraform / AWS
    infra_dir = os.path.abspath(args.infra_dir)
    print(f"Infrastructure dir: {infra_dir}")

    print("Fetching API endpoint from Terraform...")
    api_endpoint = get_terraform_output("pos_api_endpoint", infra_dir)
    print(f"  API endpoint: {api_endpoint}")

    print("Fetching API key…")
    api_key_id = get_terraform_output("pos_api_key_id", infra_dir)
    region = get_terraform_output("aws_region", infra_dir)
    api_key_value = get_api_key_value(api_key_id, region)
    print("  API key retrieved ✓")

    # Shared session with API key header
    session = requests.Session()
    session.headers.update({"x-api-key": api_key_value})

    run_traffic(api_endpoint, session, args.count, args.rate)


if __name__ == "__main__":
    main()
