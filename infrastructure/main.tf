terraform {
  required_version = ">= 1.0"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = var.aws_region
}

# Get the latest Amazon Linux 2023 AMI
data "aws_ami" "amazon_linux" {
  most_recent = true
  owners      = ["amazon"]

  filter {
    name   = "name"
    values = ["al2023-ami-*-arm64"]
  }

  filter {
    name   = "virtualization-type"
    values = ["hvm"]
  }
}

# Get current AWS account ID
data "aws_caller_identity" "current" {}

# Security Group - Allow HTTP and SSH
resource "aws_security_group" "app_sg" {
  name        = "${var.app_name}-sg"
  description = "Allow HTTP and SSH"

  # SSH
  ingress {
    from_port   = 22
    to_port     = 22
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  # HTTP
  ingress {
    from_port   = 80
    to_port     = 80
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  # Frontend (React dev server)
  ingress {
    from_port   = 8080
    to_port     = 8080
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  # Employee site (Vite HTTPS)
  ingress {
    from_port   = 5174
    to_port     = 5174
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  # Backend (Go API)
  ingress {
    from_port   = 3000
    to_port     = 3000
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  # Allow all outbound traffic
  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = {
    Name = "${var.app_name}-sg"
  }
}

# Backend EC2 Instance
resource "aws_instance" "backend" {
  ami             = data.aws_ami.amazon_linux.id
  instance_type   = var.backend_instance_type
  security_groups = [aws_security_group.app_sg.name]
  key_name        = var.ec2_key_pair
  iam_instance_profile = data.aws_iam_instance_profile.backend_profile.name

  root_block_device {
    volume_size = var.backend_root_volume_size
    volume_type = "gp3"
  }

  user_data = <<-EOF
              #!/bin/bash
              yum update -y
              yum install -y golang git
              EOF

  tags = {
    Name = "${var.app_name}-backend"
  }
}

# Elastic IP for backend (keeps public IP stable across stop/start)
resource "aws_eip" "backend" {
  instance = aws_instance.backend.id
  domain   = "vpc"

  tags = {
    Name = "${var.app_name}-backend-eip"
  }
}

# Frontend EC2 Instance
resource "aws_instance" "frontend" {
  ami             = data.aws_ami.amazon_linux.id
  instance_type   = var.frontend_instance_type
  security_groups = [aws_security_group.app_sg.name]
  key_name        = var.ec2_key_pair

  root_block_device {
    volume_size = var.frontend_root_volume_size
    volume_type = "gp3"
  }

  user_data = <<-EOF
              #!/bin/bash
              yum update -y
              curl -fsSL https://rpm.nodesource.com/setup_20.x | bash -
              yum install -y nodejs git
              EOF

  tags = {
    Name = "${var.app_name}-frontend"
  }
}

# Elastic IP for frontend (keeps public IP stable across stop/start)
resource "aws_eip" "frontend" {
  instance = aws_instance.frontend.id
  domain   = "vpc"

  tags = {
    Name = "${var.app_name}-frontend-eip"
  }
}

# Employee Frontend EC2 Instance
resource "aws_instance" "employee_frontend" {
  ami             = data.aws_ami.amazon_linux.id
  instance_type   = var.employee_instance_type
  security_groups = [aws_security_group.app_sg.name]
  key_name        = var.ec2_key_pair

  root_block_device {
    volume_size = var.employee_root_volume_size
    volume_type = "gp3"
  }

  user_data = <<-EOF
              #!/bin/bash
              yum update -y
              curl -fsSL https://rpm.nodesource.com/setup_20.x | bash -
              yum install -y nodejs git
              EOF

  tags = {
    Name = "${var.app_name}-employee-frontend"
  }
}

# Elastic IP for employee frontend (keeps public IP stable across stop/start)
resource "aws_eip" "employee_frontend" {
  instance = aws_instance.employee_frontend.id
  domain   = "vpc"

  tags = {
    Name = "${var.app_name}-employee-frontend-eip"
  }
}

# S3 Bucket for Images
resource "aws_s3_bucket" "images" {
  # Prefer caller/account-scoped default to avoid collisions; override via variable if needed.
  bucket = var.images_bucket_name != "" ? var.images_bucket_name : "${var.app_name}-${data.aws_caller_identity.current.account_id}-images"

  tags = {
    Name = "${var.app_name}-images"
  }
}

# DynamoDB Table - Products
resource "aws_dynamodb_table" "products" {
  name           = "Products"
  billing_mode   = "PAY_PER_REQUEST"  # On-demand pricing (cheaper for low traffic)
  hash_key       = "ProductID"

  attribute {
    name = "ProductID"
    type = "S"
  }

  attribute {
    name = "CategoryID"
    type = "S"
  }

  # GSI for querying products by category
  global_secondary_index {
    name            = "CategoryID-index"
    hash_key        = "CategoryID"
    projection_type = "ALL"
  }

  tags = {
    Name = "${var.app_name}-products"
  }
}

# DynamoDB Table - Categories
resource "aws_dynamodb_table" "categories" {
  name         = "Categories"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "CategoryID"

  attribute {
    name = "CategoryID"
    type = "S"
  }

  tags = {
    Name = "${var.app_name}-categories"
  }
}

# DynamoDB Table - Stores
resource "aws_dynamodb_table" "stores" {
  name         = "Stores"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "StoreID"

  attribute {
    name = "StoreID"
    type = "S"
  }

  tags = {
    Name = "${var.app_name}-stores"
  }
}

# DynamoDB Table - Inventory
resource "aws_dynamodb_table" "inventory" {
  name         = "Inventory"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "StoreID"
  range_key    = "ProductID"

  attribute {
    name = "StoreID"
    type = "S"
  }

  attribute {
    name = "ProductID"
    type = "S"
  }

  tags = {
    Name = "${var.app_name}-inventory"
  }
}

# DynamoDB Table - Sales
resource "aws_dynamodb_table" "sales" {
  name         = "Sales"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "SalesID"

  attribute {
    name = "SalesID"
    type = "S"
  }

  attribute {
    name = "StoreID"
    type = "S"
  }

  # GSI for querying sales by store
  global_secondary_index {
    name            = "StoreID-index"
    hash_key        = "StoreID"
    projection_type = "ALL"
  }

  tags = {
    Name = "${var.app_name}-sales"
  }
}

# DynamoDB Table - Transactions (records every inventory deduction with pricing)
resource "aws_dynamodb_table" "transactions" {
  name         = "Transactions"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "TransactionID"

  attribute {
    name = "TransactionID"
    type = "S"
  }

  attribute {
    name = "StoreID"
    type = "S"
  }

  attribute {
    name = "ProductID"
    type = "S"
  }

  attribute {
    name = "Timestamp"
    type = "N"
  }

  global_secondary_index {
    name            = "StoreID-Timestamp-index"
    hash_key        = "StoreID"
    range_key       = "Timestamp"
    projection_type = "ALL"
  }

  global_secondary_index {
    name            = "ProductID-Timestamp-index"
    hash_key        = "ProductID"
    range_key       = "Timestamp"
    projection_type = "ALL"
  }

  tags = {
    Name = "${var.app_name}-transactions"
  }
}

# DynamoDB Table - Report Schedules
resource "aws_dynamodb_table" "report_schedules" {
  name         = "ReportSchedules"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "ScheduleID"

  attribute {
    name = "ScheduleID"
    type = "S"
  }

  tags = {
    Name = "${var.app_name}-report-schedules"
  }
}

# DynamoDB Table - Reports (metadata for generated CSV reports)
resource "aws_dynamodb_table" "reports" {
  name         = "Reports"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "ScheduleID"
  range_key    = "ReportID"

  attribute {
    name = "ScheduleID"
    type = "S"
  }

  attribute {
    name = "ReportID"
    type = "S"
  }

  tags = {
    Name = "${var.app_name}-reports"
  }
}

# S3 Bucket for generated report CSV files
resource "aws_s3_bucket" "reports" {
  bucket = "${var.app_name}-${data.aws_caller_identity.current.account_id}-reports"

  tags = {
    Name = "${var.app_name}-reports"
  }
}