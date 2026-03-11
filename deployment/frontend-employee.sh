#!/bin/bash

# Deploy employee frontend to EC2 instance

set -euo pipefail

# Configuration
KEY_FILE="../infrastructure/log.pem"
EC2_USER="ec2-user"

# Get employee/frontend backend IPs and Cognito details from terraform outputs
cd ../infrastructure
EMPLOYEE_FRONTEND_IP=$(terraform output -raw employee_frontend_public_ip)
BACKEND_PUBLIC_IP=$(terraform output -raw backend_public_ip)
EMPLOYEE_FRONTEND_URL=$(terraform output -raw employee_frontend_url)
COGNITO_DOMAIN=$(terraform output -raw cognito_hosted_ui_domain)
COGNITO_USER_POOL_ID=$(terraform output -raw cognito_user_pool_id)
COGNITO_CLIENT_ID=$(terraform output -raw cognito_user_pool_client_id)
COGNITO_CALLBACK_URL=$(terraform output -raw cognito_callback_url)
COGNITO_LOGOUT_URL=$(terraform output -raw cognito_logout_url)
EMPLOYEE_FRONTEND_HOST_URL=$(terraform output -raw employee_frontend_host_url)
AWS_REGION=$(terraform output -raw aws_region)
cd ../deployment

if [ -z "$EMPLOYEE_FRONTEND_IP" ]; then
  echo "employee_frontend_public_ip output is empty" >&2
  exit 1
fi

if [ -z "$BACKEND_PUBLIC_IP" ]; then
  echo "backend_public_ip output is empty" >&2
  exit 1
fi

if [ -z "$EMPLOYEE_FRONTEND_URL" ]; then
  echo "employee_frontend_url output is empty" >&2
  exit 1
fi

if [ -z "$EMPLOYEE_FRONTEND_HOST_URL" ]; then
  echo "employee_frontend_host_url output is empty" >&2
  exit 1
fi

if [ -z "$COGNITO_DOMAIN" ] || [ -z "$COGNITO_USER_POOL_ID" ] || [ -z "$COGNITO_CLIENT_ID" ]; then
  echo "Cognito outputs missing; ensure terraform apply completed" >&2
  exit 1
fi

# Fallback to derived host if callback/logout outputs are empty (should be set by TF)
if [ -z "$COGNITO_CALLBACK_URL" ]; then
  COGNITO_CALLBACK_URL="${EMPLOYEE_FRONTEND_HOST_URL}/callback"
fi

if [ -z "$COGNITO_LOGOUT_URL" ]; then
  COGNITO_LOGOUT_URL="${EMPLOYEE_FRONTEND_HOST_URL}/login"
fi

echo "Deploying employee frontend to $EC2_USER@$EMPLOYEE_FRONTEND_IP"

# Compress employee frontend directory
echo "Compressing frontend-employee directory..."
tar -czf frontend-employee.tar.gz \
    --no-xattrs \
    -C .. frontend-employee

# Copy app bundle and systemd unit to EC2 instance
echo "Copying files to EC2 instance..."
scp -i "$KEY_FILE" frontend-employee.tar.gz "$EC2_USER@$EMPLOYEE_FRONTEND_IP:/home/$EC2_USER/"
scp -i "$KEY_FILE" grocery-employee-frontend.service "$EC2_USER@$EMPLOYEE_FRONTEND_IP:/tmp/"

# SSH and deploy
echo "Extracting and setting up on EC2 instance..."
ssh -i "$KEY_FILE" "$EC2_USER@$EMPLOYEE_FRONTEND_IP" << ENDSSH
    set -e

    echo "Extracting archive..."
    tar -xzf frontend-employee.tar.gz

    echo "Checking Node.js installation..."
    which node || echo "Node not found - ensure user_data installed it"
    node --version || true
    npm --version || true

    echo "Setting up employee frontend..."
    cd frontend-employee

    echo "Creating .env file with backend and Cognito settings..."
    echo "VITE_BACKEND_URL=" > .env
    echo "VITE_BACKEND_ORIGIN=http://${BACKEND_PUBLIC_IP}:3000" >> .env
    echo "VITE_COGNITO_DOMAIN=${COGNITO_DOMAIN}" >> .env
    echo "VITE_COGNITO_REGION=${AWS_REGION}" >> .env
    echo "VITE_COGNITO_USER_POOL_ID=${COGNITO_USER_POOL_ID}" >> .env
    echo "VITE_COGNITO_CLIENT_ID=${COGNITO_CLIENT_ID}" >> .env
    echo "VITE_REDIRECT_URI=${COGNITO_CALLBACK_URL}" >> .env
    echo "VITE_LOGOUT_URI=${COGNITO_LOGOUT_URL}" >> .env
    echo "VITE_COGNITO_SCOPES=openid profile email" >> .env

    echo "Installing dependencies (this may take a minute)..."
    npm install

    echo "Building employee frontend..."
    npm run build

    echo "Installing Vite systemd service..."
    sudo mv /tmp/grocery-employee-frontend.service /etc/systemd/system/
    sudo systemctl daemon-reload
    sudo systemctl enable grocery-employee-frontend.service
    sudo systemctl restart grocery-employee-frontend.service
    sudo systemctl status grocery-employee-frontend.service --no-pager

    echo ""
    echo "Employee frontend deployed successfully!"
    echo "HTTPS access: https://${EMPLOYEE_FRONTEND_IP}:5174"
ENDSSH

# Cleanup
rm frontend-employee.tar.gz

echo "Deployment complete!"
echo "SSH command: ssh -i $KEY_FILE $EC2_USER@$EMPLOYEE_FRONTEND_IP"
