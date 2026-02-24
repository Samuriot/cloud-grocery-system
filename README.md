# CPSC 4910 Grocery Store Project

## Overview

- This is a quarter long project support CPSC-4910: Cloud Computing
- Backend will be developed using Golang & the Fiber Library for REST API Creation
- Frontend will be developed using ReactJS & a multitude of formatting/styling libraries

## Prerequisites

- Go must be installed (>= Go 1.24.5)
- NodeJS must be installed (>=Node v24.12.0)
- Ensure that Terraform is installed (>=v1.14.3)

## .env for frontend

```
VITE_BACKEND_URL=http://$BACKEND_IP:3000
```

## .env for frontend-employee
```
VITE_BACKEND_URL=
VITE_COGNITO_DOMAIN=
VITE_COGNITO_REGION=us-east-1
VITE_COGNITO_USER_POOL_ID=
VITE_COGNITO_CLIENT_ID=
VITE_REDIRECT_URI=
VITE_LOGOUT_URI=
VITE_COGNITO_SCOPES=
```

## AWS Deployment Instructions

1. Configure all aws credentials using
    ```bash
    aws configure
    ```
2. configure aws credentials in the backend, by putting the following in a .env within ~/backend
    ```bash
    AWS_ACCESS_KEY_ID=xyz
    AWS_SECRET_ACCESS_KEY=abc
    AWS_SESSION_TOKEN=123
    AWS_REGION=us-east-1
    S3_BUCKET_NAME=s3-bucket-name
    S3_ENDPOINT_URL=https://s3.us-east-1.amazonaws.com
    # Cognito (for protected inventory routes)
    COGNITO_REGION=us-east-1
    COGNITO_USER_POOL_ID=your_pool_id
    COGNITO_CLIENT_ID=your_app_client_id
    # Optional: restrict to a scope such as "api/employee"
    # COGNITO_ALLOWED_SCOPE=api/employee
    ```
3. get a PEM access key to access your EC2 instances from Learner Lab, and place it in the infrastructure folder named log.pem
4. navigate to deployment folder, and run
    ```bash
    chmod u+x complete.sh
    ./complete.sh
    ```
5. To get a cognito profile for the employee only frontend, run scripts/create_user.py
- NOTE: you will have to change the password after logging in
    ```bash
    python3 ../scripts/create_user.py --email test@example.com --user-pool-id "$USER_POOL_ID"
    ```

## Local Backend Instructions

```
cd backend
go get .
go run main.go
```

## Backend Routes

```
/health: used for health checking the API for life
/api: main prefix for routing requests
    /categories: CRUD categories
        /:id: used for querying specific categories
    /products: CRUD products
        /:id: used for querying specific products
        /category/:categoryid: used for getting products of specific category
    /stores: Getting stores information
        /:id: used for querying a specific store
            /inventory: used for getting a store's stock
            /sales: used for getting a store's discounts
```

## Local Frontend Instructions

```
cd frontend
npm install
npm run dev
```
