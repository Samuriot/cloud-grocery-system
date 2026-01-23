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
- get a PEM access key to access your EC2 instances from Learner Lab, and place it in the infrastructure folder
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

## Local Frontend Instructions
```
cd frontend
npm install
npm run dev
```