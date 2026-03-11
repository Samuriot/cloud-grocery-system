#!/usr/bin/env python3
import argparse
import random
import string

import boto3

def gen_temp_password(length=16):
    chars = string.ascii_letters + string.digits + "!@#$%^&*()-_=+"
    return "".join(random.choice(chars) for _ in range(length))

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--email", required=True, help="Employee email")
    p.add_argument("--username", help="Optional username; defaults to email")
    p.add_argument(
        "--temp-password",
        help="Optional temp password; defaults to a generated secure string",
    )
    p.add_argument(
        "--user-pool-id",
        required=True,
        help="Cognito User Pool ID (was VITE_COGNITO_USER_POOL_ID/COGNITO_USER_POOL_ID)",
    )
    p.add_argument(
        "--aws-profile",
        help="Optional AWS profile name to use for credentials",
    )
    p.add_argument(
        "--aws-region",
        help="Optional AWS region; falls back to SDK defaults if omitted",
    )
    args = p.parse_args()

    pool_id = args.user_pool_id

    username = args.username or args.email
    temp_pw = args.temp_password or gen_temp_password()

    session_kwargs = {}
    if args.aws_profile:
        session_kwargs["profile_name"] = args.aws_profile
    session = boto3.Session(**session_kwargs)

    client_kwargs = {}
    if args.aws_region:
        client_kwargs["region_name"] = args.aws_region

    cognito = session.client("cognito-idp", **client_kwargs)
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