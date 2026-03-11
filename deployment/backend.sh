#!/bin/bash

# Deploy backend to EC2 instance

set -e

# Configuration
KEY_FILE="../infrastructure/log.pem"
BACKEND_DIR="../backend"
EC2_USER="ec2-user"

# Get backend IP from terraform outputs
cd ../infrastructure
BACKEND_IP=$(terraform output -raw backend_public_ip)
S3_BUCKET_NAME=$(terraform output -raw s3_bucket_name)
REPORTS_BUCKET=$(terraform output -raw reports_bucket_name)
AWS_REGION=$(terraform output -raw aws_region)
COGNITO_USER_POOL_ID=$(terraform output -raw cognito_user_pool_id)
COGNITO_CLIENT_ID=$(terraform output -raw cognito_user_pool_client_id)
cd ../deployment

if [ -z "$S3_BUCKET_NAME" ]; then
    echo "S3 bucket name is empty; ensure terraform outputs s3_bucket_name" >&2
    exit 1
fi

if [ -z "$AWS_REGION" ]; then
    echo "AWS region output is empty; ensure terraform outputs aws_region" >&2
    exit 1
fi

echo "Deploying backend to $EC2_USER@$BACKEND_IP"

# Compress backend directory (exclude unnecessary files)
echo "Compressing backend directory..."
tar -czf backend.tar.gz \
    --no-xattrs \
    -C .. backend \

# Copy to EC2 instance
echo "Copying files to EC2 instance..."
scp -i "$KEY_FILE" backend.tar.gz "$EC2_USER@$BACKEND_IP:/home/$EC2_USER/"

# SSH and extract
echo "Extracting and setting up on EC2 instance..."
ssh -i "$KEY_FILE" "$EC2_USER@$BACKEND_IP" << ENDSSH
    set -e
    
    echo "Extracting archive..."
    tar -xzf backend.tar.gz
    
    echo "Creating .env file..."
    cd backend
    cat > .env << EOF
AWS_REGION=${AWS_REGION}
S3_BUCKET_NAME=${S3_BUCKET_NAME}
REPORTS_BUCKET=${REPORTS_BUCKET}
S3_ENDPOINT_URL=https://s3.${AWS_REGION}.amazonaws.com
COGNITO_REGION=${AWS_REGION}
COGNITO_USER_POOL_ID=${COGNITO_USER_POOL_ID}
COGNITO_CLIENT_ID=${COGNITO_CLIENT_ID}
EOF
    echo "uploading images to s3"

    aws s3 cp ../backend/images/ s3://${S3_BUCKET_NAME}/ --recursive

    echo "Backend deployed successfully!"
    echo "To start the server, run: cd backend && go run main.go"
ENDSSH

# Cleanup
rm backend.tar.gz

echo "Deployment complete!"
echo "SSH command: ssh -i $KEY_FILE $EC2_USER@$BACKEND_IP"
