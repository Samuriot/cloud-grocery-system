echo "navigating to infrastructure directory"
cd ../infrastructure

echo "initializing terraform"
terraform init

echo "Building POS Service Lambda package..."
cd ../deployment
./package-lambda.sh
echo "Building Report Generation Lambda package..."
./package-report-lambda.sh
cd ../infrastructure

echo "checking for existing infrastructure"
if [ -f "terraform.tfstate" ] && [ -s "terraform.tfstate" ]; then
    echo "Deleting all objects from S3 bucket..."
    aws s3 rm s3://jruiz3-s3-4910 --recursive 2>/dev/null || echo "No S3 bucket or objects to delete"
    echo "Destroying existing infrastructure..."
    terraform destroy -auto-approve
else
    echo "No existing infrastructure found"
fi

echo "applying terraform configuration"
terraform apply -auto-approve

echo "navigating back to deployment directory"
cd ../deployment

echo "Waiting for EC2 instances to be ready..."
BACKEND_IP=$(cd ../infrastructure && terraform output -raw backend_public_ip)
FRONTEND_IP=$(cd ../infrastructure && terraform output -raw frontend_public_ip)
KEY_FILE="../infrastructure/log.pem"

# Wait for backend SSH to be ready
echo "Waiting for backend SSH ($BACKEND_IP)..."
for i in {1..30}; do
    if ssh -i "$KEY_FILE" -o ConnectTimeout=5 -o StrictHostKeyChecking=no ec2-user@$BACKEND_IP "echo 'SSH ready'" &>/dev/null; then
        echo "Backend SSH is ready!"
        break
    fi
    echo "Attempt $i/30: Backend not ready yet, waiting..."
    sleep 10
done

# Wait for frontend SSH to be ready
echo "Waiting for frontend SSH ($FRONTEND_IP)..."
for i in {1..30}; do
    if ssh -i "$KEY_FILE" -o ConnectTimeout=5 -o StrictHostKeyChecking=no ec2-user@$FRONTEND_IP "echo 'SSH ready'" &>/dev/null; then
        echo "Frontend SSH is ready!"
        break
    fi
    echo "Attempt $i/30: Frontend not ready yet, waiting..."
    sleep 10
done

echo "running backend.sh"
./backend.sh

echo ""
echo "Seeding DynamoDB with mock data..."
cd ../backend
go run scripts/seed-dynamodb.go
cd ../deployment

echo ""
echo "running frontend.sh"
./frontend.sh

echo ""
echo "running setup-systemd.sh"
./setup-systemd.sh

echo ""
echo "===== Deployment Complete ====="
echo ""
echo "EC2 Instances:"
echo "Backend URL: $(cd ../infrastructure && terraform output -raw backend_url)"
echo "Frontend URL: $(cd ../infrastructure && terraform output -raw frontend_url)"
echo ""
echo "Lambda & API Gateway:"
echo "POS Service Lambda: $(cd ../infrastructure && terraform output -raw pos_service_lambda_name)"
echo "API Gateway Endpoint: $(cd ../infrastructure && terraform output -raw pos_api_endpoint)"
echo "Health Check: $(cd ../infrastructure && terraform output -raw pos_api_full_url)"
echo ""
echo "Test the health endpoint:"
echo "curl $(cd ../infrastructure && terraform output -raw pos_api_full_url)"