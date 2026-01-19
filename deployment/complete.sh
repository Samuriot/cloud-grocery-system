echo "navigating to infrastructure directory"
cd ../infrastructure

echo "checking to see if infrastructure already initialized"
if terraform state list &>/dev/null; then
    echo "Deleting all objects from S3 bucket..."
    aws s3 rm s3://jruiz3-s3-4910 --recursive || echo "No S3 bucket or objects to delete"
    terraform destroy -auto-approve
else
    echo "No infrastructure to destroy"
fi

echo "initializing & running terraform"
terraform init
terraform apply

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
echo "running frontend.sh"
./frontend.sh

echo ""
echo "running setup-systemd.sh"
./setup-systemd.sh