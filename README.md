# CPSC 4910 Grocery Store Project

## Overview
- This is a quarter long project support CPSC-4910: Cloud Computing
- Backend will be developed using Golang & the Fiber Library for REST API Creation
- Frontend will be developed using ReactJS & a multitude of formatting/styling libraries

## Prerequisites
- Go must be installed (>= Go 1.24.5)
- NodeJS must be installed (>=Node v24.12.0)

## Required Files
- .env file in ~/backend
```
AWS_ACCESS_KEY_ID
AWS_SECRET_ACCESS_KEY
S3_BUCKET_NAME
S3_ENDPOINT_URL
AWS_REGION
```

## Backend Instructions
```
cd backend
go get .
go run main.go
```

## Frontend Instructions
```
cd frontend
npm install
npm run dev
```