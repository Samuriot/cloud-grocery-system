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

## AWS Deployment Instructions
- configure all aws credentials using 
```
aws configure
```
- get a PEM access key to access your EC2 instances from Learner Lab, and place it in the infrastructure folder named log.pem
- navigate to deployment folder, and run 
```
chmod u+x complete.sh
./complete.sh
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