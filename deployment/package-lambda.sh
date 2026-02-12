#!/bin/bash
set -e

echo "Building POS Service Lambda deployment package with Layers..."

# Navigate to pos_service directory
cd "$(dirname "$0")/../pos_service"

# Clean up old builds
echo "Cleaning up old builds..."
rm -rf package layer pos_service.zip pos_service_layer.zip

# Create layer package directory (Lambda layers require python/ subdirectory)
echo "Creating Lambda Layer structure..."
mkdir -p layer/python

# Install dependencies to layer
echo "Installing dependencies to Lambda Layer..."
pip install -r requirements.txt \
  -t layer/python/ \
  --platform manylinux2014_x86_64 \
  --python-version 311 \
  --only-binary=:all: \
  --upgrade 2>/dev/null || \
pip install -r requirements.txt \
  -t layer/python/ \
  --upgrade

# Remove unnecessary files from layer to reduce size
echo "Cleaning up layer files..."
cd layer/python
find . -type d -name "__pycache__" -exec rm -rf {} + 2>/dev/null || true
find . -type d -name "*.dist-info" -exec rm -rf {} + 2>/dev/null || true
find . -type d -name "tests" -exec rm -rf {} + 2>/dev/null || true
find . -type f -name "*.pyc" -delete 2>/dev/null || true
find . -type f -name "*.pyo" -delete 2>/dev/null || true
cd ../..

# Create layer zip file
echo "Creating layer zip..."
cd layer
zip -r ../pos_service_layer.zip . -q
cd ..

# Create application package directory
echo "Creating application package..."
mkdir -p package

# Copy only application code (not dependencies)
echo "Copying application code..."
cp main.py package/
cp -r db package/
[ -d services ] && cp -r services package/

# Remove unnecessary files from package
echo "Cleaning up application files..."
cd package
find . -type d -name "__pycache__" -exec rm -rf {} + 2>/dev/null || true
find . -type d -name "*.dist-info" -exec rm -rf {} + 2>/dev/null || true
find . -type f -name "*.pyc" -delete 2>/dev/null || true
find . -type f -name "*.pyo" -delete 2>/dev/null || true

# Create application zip
echo "Creating application zip..."
zip -r ../pos_service.zip . -q
cd ..

# Get sizes
LAYER_SIZE=$(du -h pos_service_layer.zip | cut -f1)
CODE_SIZE=$(du -h pos_service.zip | cut -f1)
echo "Layer package created: pos_service_layer.zip ($LAYER_SIZE)"
echo "Code package created: pos_service.zip ($CODE_SIZE)"

# Clean up
echo "Cleaning up temporary files..."
rm -rf package layer

echo ""
echo "Code package contents (first 10 files):"
unzip -l pos_service.zip | head -10
echo ""
echo "Ready to deploy with Terraform!"
echo "   Run: cd ../infrastructure && terraform apply"
