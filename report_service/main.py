#!/usr/bin/env python3
"""
Report Generator Lambda — triggered every minute by EventBridge.

Scans the ReportSchedules table for active schedules that are due,
generates a CSV report for each, uploads it to S3, and writes metadata
to the Reports table.
"""

import boto3
import csv
import io
import os
import uuid
from datetime import datetime
from boto3.dynamodb.conditions import Key, Attr
from decimal import Decimal

# ---------------------------------------------------------------------------
# AWS clients / tables
# ---------------------------------------------------------------------------
dynamodb = boto3.resource("dynamodb")
s3 = boto3.client("s3")

schedules_table = dynamodb.Table("ReportSchedules")
reports_table   = dynamodb.Table("Reports")
transactions_table = dynamodb.Table("Transactions")
products_table  = dynamodb.Table("Products")

REPORTS_BUCKET = os.environ.get("REPORTS_BUCKET", "grocery-reports")

# ---------------------------------------------------------------------------
# Mappings (seconds)
# ---------------------------------------------------------------------------
FREQUENCY_SECONDS = {
    "minute": 60,
    "hour":   3600,
    "day":    86400,
    "week":   604800,
}

LOOKBACK_SECONDS = {
    "hour": 3600,
    "day":  86400,
    "week": 604800,
}


# ---------------------------------------------------------------------------
# Lambda handler
# ---------------------------------------------------------------------------
def handler(event, context):
    """Entry-point called by EventBridge every minute."""
    now = int(datetime.now().timestamp())

    # Fetch all active schedules
    schedules = _scan_active_schedules()
    print(f"Found {len(schedules)} active schedule(s)")

    for schedule in schedules:
        schedule_id = schedule["ScheduleID"]
        frequency   = schedule.get("Frequency", "minute")
        last_run    = int(schedule.get("LastRunAt", 0))
        freq_seconds = FREQUENCY_SECONDS.get(frequency, 60)

        if now - last_run >= freq_seconds:
            try:
                _generate_report(schedule, now)
                # Mark schedule as just-run
                schedules_table.update_item(
                    Key={"ScheduleID": schedule_id},
                    UpdateExpression="SET LastRunAt = :now",
                    ExpressionAttributeValues={":now": now},
                )
                print(f"Schedule {schedule_id}: report generated")
            except Exception as exc:
                print(f"Schedule {schedule_id}: ERROR – {exc}")

    return {"statusCode": 200, "body": "OK"}


# ---------------------------------------------------------------------------
# Core report generation
# ---------------------------------------------------------------------------
def _generate_report(schedule: dict, now: int):
    schedule_id = schedule["ScheduleID"]
    lookback    = schedule.get("LookbackWindow", "hour")
    filter_type = schedule.get("FilterType", "all")
    filter_value = schedule.get("FilterValue", "")

    lookback_secs = LOOKBACK_SECONDS.get(lookback, 3600)
    start_ts = now - lookback_secs
    end_ts   = now

    # Collect transactions
    if filter_type == "store":
        transactions = _query_by_store(filter_value, start_ts, end_ts)
    elif filter_type == "category":
        transactions = _query_by_category(filter_value, start_ts, end_ts)
    else:
        transactions = _query_all(start_ts, end_ts)

    # Aggregate by product
    agg: dict = {}
    for tx in transactions:
        pid = tx["ProductID"]
        if pid not in agg:
            agg[pid] = {
                "product_id":     pid,
                "product_name":   tx.get("ProductName", ""),
                "total_quantity": 0,
                "total_revenue":  0.0,
            }
        agg[pid]["total_quantity"] += int(tx.get("Quantity", 0))
        agg[pid]["total_revenue"]  += float(tx.get("Revenue", 0))

    # Build CSV
    buf = io.StringIO()
    writer = csv.writer(buf)
    writer.writerow(["Product Barcode", "Product Name", "Total Quantity", "Total Revenue"])
    for pid in sorted(agg):
        d = agg[pid]
        writer.writerow([d["product_id"], d["product_name"],
                         d["total_quantity"], f"{d['total_revenue']:.2f}"])

    # Upload to S3
    report_id = str(uuid.uuid4())
    s3_key = f"reports/{schedule_id}/{report_id}.csv"
    s3.put_object(
        Bucket=REPORTS_BUCKET,
        Key=s3_key,
        Body=buf.getvalue(),
        ContentType="text/csv",
    )

    # Write metadata
    reports_table.put_item(Item={
        "ScheduleID":    schedule_id,
        "ReportID":      report_id,
        "S3Key":         s3_key,
        "GeneratedAt":   now,
        "LookbackStart": start_ts,
        "LookbackEnd":   end_ts,
        "RecordCount":   len(agg),
    })

    print(f"  → report {report_id}: {len(agg)} product(s), "
          f"window {start_ts}–{end_ts}")


# ---------------------------------------------------------------------------
# Transaction query helpers
# ---------------------------------------------------------------------------
def _scan_active_schedules() -> list:
    items = []
    resp = schedules_table.scan(
        FilterExpression=Attr("Status").eq("active"),
    )
    items.extend(resp.get("Items", []))
    while "LastEvaluatedKey" in resp:
        resp = schedules_table.scan(
            FilterExpression=Attr("Status").eq("active"),
            ExclusiveStartKey=resp["LastEvaluatedKey"],
        )
        items.extend(resp.get("Items", []))
    return items


def _query_by_store(store_id: str, start_ts: int, end_ts: int) -> list:
    items = []
    resp = transactions_table.query(
        IndexName="StoreID-Timestamp-index",
        KeyConditionExpression=(
            Key("StoreID").eq(store_id) & Key("Timestamp").between(start_ts, end_ts)
        ),
    )
    items.extend(resp.get("Items", []))
    while "LastEvaluatedKey" in resp:
        resp = transactions_table.query(
            IndexName="StoreID-Timestamp-index",
            KeyConditionExpression=(
                Key("StoreID").eq(store_id) & Key("Timestamp").between(start_ts, end_ts)
            ),
            ExclusiveStartKey=resp["LastEvaluatedKey"],
        )
        items.extend(resp.get("Items", []))
    return items


def _query_by_category(category_id: str, start_ts: int, end_ts: int) -> list:
    """Find products in category, then query transactions for each."""
    # Scan Products (only ~12 items) and filter by CategoryIDs list
    prod_resp = products_table.scan()
    product_ids = [
        item["ProductID"]
        for item in prod_resp.get("Items", [])
        if category_id in item.get("CategoryIDs", [])
    ]

    all_tx: list = []
    for pid in product_ids:
        all_tx.extend(_query_by_product(pid, start_ts, end_ts))
    return all_tx


def _query_by_product(product_id: str, start_ts: int, end_ts: int) -> list:
    items = []
    resp = transactions_table.query(
        IndexName="ProductID-Timestamp-index",
        KeyConditionExpression=(
            Key("ProductID").eq(product_id) & Key("Timestamp").between(start_ts, end_ts)
        ),
    )
    items.extend(resp.get("Items", []))
    while "LastEvaluatedKey" in resp:
        resp = transactions_table.query(
            IndexName="ProductID-Timestamp-index",
            KeyConditionExpression=(
                Key("ProductID").eq(product_id) & Key("Timestamp").between(start_ts, end_ts)
            ),
            ExclusiveStartKey=resp["LastEvaluatedKey"],
        )
        items.extend(resp.get("Items", []))
    return items


def _query_all(start_ts: int, end_ts: int) -> list:
    """Scan with time filter — acceptable at assignment scale."""
    items = []
    resp = transactions_table.scan(
        FilterExpression=Attr("Timestamp").between(start_ts, end_ts),
    )
    items.extend(resp.get("Items", []))
    while "LastEvaluatedKey" in resp:
        resp = transactions_table.scan(
            FilterExpression=Attr("Timestamp").between(start_ts, end_ts),
            ExclusiveStartKey=resp["LastEvaluatedKey"],
        )
        items.extend(resp.get("Items", []))
    return items
