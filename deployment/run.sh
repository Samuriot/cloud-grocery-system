#!/bin/bash

# Run backend and frontend services on EC2 instances

set -e

# Configuration
KEY_FILE="../infrastructure/log.pem"
EC2_USER="ec2-user"

# Get IPs from terraform outputs
cd ../infrastructure
BACKEND_IP=$(terraform output -raw backend_public_ip)
FRONTEND_IP=$(terraform output -raw frontend_public_ip)
cd ../deployment

echo "Starting backend on $BACKEND_IP:3000..."
ssh -i "$KEY_FILE" "$EC2_USER@$BACKEND_IP" << 'BACKEND_SSH' &
    cd backend
    echo "Starting Go backend server..."
    go run main.go
BACKEND_SSH

echo "Starting frontend on $FRONTEND_IP:4173..."
ssh -i "$KEY_FILE" "$EC2_USER@$FRONTEND_IP" << 'FRONTEND_SSH' &
    cd frontend
    echo "Starting Vite preview server..."
    npx vite preview --host 0.0.0.0
FRONTEND_SSH

echo ""
echo "Services starting..."
echo "Frontend URL: http://$FRONTEND_IP:8080"
echo "Backend URL: http://$BACKEND_IP:3000"
echo ""
echo "Press Ctrl+C to stop (note: this will close both SSH sessions)"
echo ""

# Wait for background processes
wait
