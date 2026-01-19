#############################################
# Use existing IAM role and instance profile for backend EC2 (LabRole)
#############################################

data "aws_iam_role" "backend_role" {
  name = "LabRole"
}

data "aws_iam_instance_profile" "backend_profile" {
  name = var.iam_instance_profile_name
}
