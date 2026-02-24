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
5. To get a cognito profile manually for the employee only frontend, run scripts/create_user.py
- NOTE: you will have to change the password after logging in
    ```bash
    python3 ../scripts/create_user.py --email test@example.com --user-pool-id "$USER_POOL_ID"
    ```

### NOTE: The employee frontend will have a warning regarding ssl, this is because for cognito to function, it needs to run on https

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
        GET    /              - get all categories
        GET    /:id           - get a specific category
        POST   /              - create a category
        PUT    /:id           - update a category
        DELETE /:id           - delete a category
    /products: CRUD products
        GET    /              - get all products
        GET    /:id           - get a specific product
        GET    /category/:categoryId - get products by category
        POST   /              - create a product
        PUT    /:id           - update a product
        DELETE /:id           - delete a product
    /stores: store and inventory management
        GET    /              - get all stores
        GET    /:id           - get a specific store
        GET    /:id/inventory - get a store's inventory
        GET    /:id/sales     - get a store's sales
        # Protected (requires Cognito JWT)
        POST   /:id/inventory              - add an inventory item
        PUT    /:id/inventory/:productId   - update inventory quantity
        DELETE /:id/inventory/:productId   - remove an inventory item
```

## Local Frontend Instructions

```
cd frontend
npm install
npm run dev
```
