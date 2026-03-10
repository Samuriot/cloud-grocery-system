#!/bin/bash
set -e

echo "Building Report Service Lambda deployment package with Layers..."

cd "$(dirname "$0")/../report_service"

rm -rf package layer report_service.zip report_service_layer.zip

# ---- Layer (dependencies) ----
mkdir -p layer/python

pip install -r requirements.txt \
  -t layer/python/ \
  --platform manylinux2014_x86_64 \
  --python-version 311 \
  --only-binary=:all: \
  --upgrade 2>/dev/null || \
pip install -r requirements.txt \
  -t layer/python/ \
  --upgrade

cd layer/python
find . -type d -name "__pycache__" -exec rm -rf {} + 2>/dev/null || true
find . -type d -name "*.dist-info" -exec rm -rf {} + 2>/dev/null || true
find . -type d -name "tests" -exec rm -rf {} + 2>/dev/null || true
find . -type f -name "*.pyc" -delete 2>/dev/null || true
find . -type f -name "*.pyo" -delete 2>/dev/null || true
cd ../..

cd layer
zip -r ../report_service_layer.zip . -q
cd ..

# ---- Code package ----
mkdir -p package
cp main.py package/

cd package
find . -type d -name "__pycache__" -exec rm -rf {} + 2>/dev/null || true
find . -type f -name "*.pyc" -delete 2>/dev/null || true

zip -r ../report_service.zip . -q
cd ..

LAYER_SIZE=$(du -h report_service_layer.zip | cut -f1)
CODE_SIZE=$(du -h report_service.zip | cut -f1)
echo "Layer package created: report_service_layer.zip ($LAYER_SIZE)"
echo "Code package created:  report_service.zip ($CODE_SIZE)"

rm -rf package layer

echo ""
echo "Ready to deploy with Terraform!"
echo "   Run: cd ../infrastructure && terraform apply"
