variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "app_name" {
  description = "Application name"
  type        = string
  default     = "grocery"
}

variable "backend_instance_type" {
  description = "EC2 instance type for backend"
  type        = string
  default     = "t4g.small"
}

variable "frontend_instance_type" {
  description = "EC2 instance type for frontend"
  type        = string
  default     = "t4g.small"
}

variable "employee_instance_type" {
  description = "EC2 instance type for employee frontend"
  type        = string
  default     = "t4g.small"
}

variable "backend_root_volume_size" {
  description = "Root volume size (GB) for backend instance; increase if snapshot requires more space"
  type        = number
  default     = 50
}

variable "frontend_root_volume_size" {
  description = "Root volume size (GB) for customer frontend instance"
  type        = number
  default     = 50
}

variable "employee_root_volume_size" {
  description = "Root volume size (GB) for employee frontend instance"
  type        = number
  default     = 50
}

variable "images_bucket_name" {
  description = "Optional explicit S3 bucket name for images; leave blank to auto-generate account-scoped name"
  type        = string
  default     = ""
}

variable "allowed_cidr_blocks" {
  description = "CIDR blocks allowed to access the EC2 instance"
  type        = list(string)
  default     = ["0.0.0.0/0"] # Restrict this in production
}

variable "key_pair_name" {
  description = "Name of the AWS key pair for EC2 instance access"
  type        = string
  default     = ""
}

variable "iam_instance_profile_name" {
  description = "Name of the IAM instance profile to use for EC2 instances"
  type        = string
  default     = "LabInstanceProfile"
}

variable "ec2_key_pair" {
  description = "Name of the key pair to use for SSH access to EC2 instances"
  type        = string
  default     = "vockey"
}

variable "cognito_callback_urls" {
  type        = list(string)
  description = "Allowed callback URLs for hosted UI"
  default     = ["http://localhost:5174/callback"]
}

variable "cognito_logout_urls" {
  type        = list(string)
  description = "Allowed logout URLs for hosted UI"
  default     = ["http://localhost:5174/login"]
}

variable "cognito_domain_prefix" {
  type        = string
  description = "Unique prefix for Cognito hosted UI domain"
  default     = "your-unique-employee-domain"
}