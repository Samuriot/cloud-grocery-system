#!/bin/bash

# Setup systemd services for backend and frontend

set -e

# Configuration
KEY_FILE="../infrastructure/log.pem"
EC2_USER="ec2-user"

# Get IPs from terraform outputs
cd ../infrastructure
BACKEND_IP=$(terraform output -raw backend_public_ip)
FRONTEND_IP=$(terraform output -raw frontend_public_ip)
cd ../deployment

echo "Setting up systemd service for backend on $BACKEND_IP..."
scp -i "$KEY_FILE" grocery-backend.service "$EC2_USER@$BACKEND_IP:/tmp/"
ssh -i "$KEY_FILE" "$EC2_USER@$BACKEND_IP" << 'EOF'
    sudo mv /tmp/grocery-backend.service /etc/systemd/system/
    sudo systemctl daemon-reload
    sudo systemctl enable grocery-backend.service
    sudo systemctl start grocery-backend.service
    echo "Backend service status:"
    sudo systemctl status grocery-backend.service --no-pager
EOF

echo ""
echo "Setting up systemd service for frontend on $FRONTEND_IP..."
scp -i "$KEY_FILE" grocery-frontend.service "$EC2_USER@$FRONTEND_IP:/tmp/"
ssh -i "$KEY_FILE" "$EC2_USER@$FRONTEND_IP" << 'EOF'
    sudo mv /tmp/grocery-frontend.service /etc/systemd/system/
    sudo systemctl daemon-reload
    sudo systemctl enable grocery-frontend.service
    sudo systemctl start grocery-frontend.service
    echo "Frontend service status:"
    sudo systemctl status grocery-frontend.service --no-pager
EOF

echo ""
echo "Setup complete!"
echo "Backend URL: http://$BACKEND_IP:3000"
echo "Frontend URL: http://$FRONTEND_IP:4173"
echo ""
echo "Useful commands:"
echo "  Check backend status:  ssh -i $KEY_FILE $EC2_USER@$BACKEND_IP 'sudo systemctl status grocery-backend'"
echo "  Check frontend status: ssh -i $KEY_FILE $EC2_USER@$FRONTEND_IP 'sudo systemctl status grocery-frontend'"
echo "  View backend logs:     ssh -i $KEY_FILE $EC2_USER@$BACKEND_IP 'sudo journalctl -u grocery-backend -f'"
echo "  View frontend logs:    ssh -i $KEY_FILE $EC2_USER@$FRONTEND_IP 'sudo journalctl -u grocery-frontend -f'"
echo "  Restart backend:       ssh -i $KEY_FILE $EC2_USER@$BACKEND_IP 'sudo systemctl restart grocery-backend'"
echo "  Restart frontend:      ssh -i $KEY_FILE $EC2_USER@$FRONTEND_IP 'sudo systemctl restart grocery-frontend'"
