#!/bin/bash

# Deploy frontend to EC2 instance

set -e

# Configuration
KEY_FILE="../infrastructure/log.pem"
EC2_USER="ec2-user"

# Get frontend/backend IPs from terraform outputs
cd ../infrastructure
FRONTEND_IP=$(terraform output -raw frontend_public_ip)
BACKEND_PUBLIC_IP=$(terraform output -raw backend_public_ip)
cd ../deployment

echo "Deploying frontend to $EC2_USER@$FRONTEND_IP"

# Compress frontend directory
echo "Compressing frontend directory..."
tar -czf frontend.tar.gz \
    --no-xattrs \
    -C .. frontend

# Copy to EC2 instance
echo "Copying files to EC2 instance..."
scp -i "$KEY_FILE" frontend.tar.gz "$EC2_USER@$FRONTEND_IP:/home/$EC2_USER/"

# SSH and extract
echo "Extracting and setting up on EC2 instance..."
ssh -i "$KEY_FILE" "$EC2_USER@$FRONTEND_IP" << ENDSSH
    set -e
    
    echo "Extracting archive..."
    tar -xzf frontend.tar.gz
    
    echo "Checking Node.js installation..."
    which node || echo "Node not found - run user_data script first"
    node --version || true
    npm --version || true
    
    echo "Setting up frontend..."
    cd frontend
    
    echo "Creating .env file with backend URL..."
    cat > .env << EOF
VITE_BACKEND_URL=http://$BACKEND_PUBLIC_IP:3000
EOF
    
    echo "Installing dependencies (this may take a minute)..."
    npm install
    
    echo "Building frontend..."
    npm run build
    
    echo "Frontend deployed successfully!"
    echo "To start the dev server, run: cd frontend && npm run dev"
    echo "To serve the production build, run: cd frontend && npx vite preview"
ENDSSH

# Cleanup
rm frontend.tar.gz

echo "Deployment complete!"
echo "SSH command: ssh -i $KEY_FILE $EC2_USER@$FRONTEND_IP"
