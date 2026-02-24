#!/usr/bin/env python3
import argparse
import os
import random
import string
from pathlib import Path

import boto3

def gen_temp_password(length=16):
    chars = string.ascii_letters + string.digits + "!@#$%^&*()-_=+"
    return "".join(random.choice(chars) for _ in range(length))


def load_env_from_file(env_path: Path) -> None:
    """Minimal .env loader to avoid extra deps."""
    if not env_path.exists():
        return
    for line in env_path.read_text().splitlines():
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        if "=" not in line:
            continue
        key, value = line.split("=", 1)
        key, value = key.strip(), value.strip()
        if key and key not in os.environ:
            os.environ[key] = value

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--email", required=True, help="Employee email")
    p.add_argument("--username", help="Optional username; defaults to email")
    p.add_argument(
        "--temp-password",
        help="Optional temp password; defaults to a generated secure string",
    )
    args = p.parse_args()

    # Load .env from the scripts directory if present
    load_env_from_file(Path(__file__).resolve().parent / ".env")

    # Pool ID comes from environment to avoid CLI secrets
    pool_id = os.getenv("VITE_COGNITO_USER_POOL_ID") or os.getenv(
        "COGNITO_USER_POOL_ID"
    )
    if not pool_id:
        raise SystemExit(
            "Set VITE_COGNITO_USER_POOL_ID (or COGNITO_USER_POOL_ID) in the environment"
        )

    username = args.username or args.email
    temp_pw = args.temp_password or gen_temp_password()

    cognito = boto3.client("cognito-idp")
    resp = cognito.admin_create_user(
        UserPoolId=pool_id,
        Username=username,
        TemporaryPassword=temp_pw,
        UserAttributes=[
            {"Name": "email", "Value": args.email},
            {"Name": "email_verified", "Value": "true"},
        ],
        MessageAction="SUPPRESS",  # don't send email; we return the temp pw
    )
    print(f"Created user {username} in pool {pool_id} with temp password: {temp_pw}")
    print(f"User status: {resp['User']['UserStatus']}")

if __name__ == "__main__":
    main()