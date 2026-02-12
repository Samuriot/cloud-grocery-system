output "backend_public_ip" {
  description = "Public IP address of the backend instance"
  value       = coalesce(try(aws_eip.backend.public_ip, null), aws_instance.backend.public_ip)
}

output "backend_private_ip" {
  description = "Private IP address of the backend instance"
  value       = aws_instance.backend.private_ip
}

output "backend_url" {
  description = "URL of the backend API"
  value       = "http://${aws_instance.backend.public_ip}:3000"
}

output "frontend_public_ip" {
  description = "Public IP address of the frontend instance"
  value       = coalesce(try(aws_eip.frontend.public_ip, null), aws_instance.frontend.public_ip)
}

output "frontend_private_ip" {
  description = "Private IP address of the frontend instance"
  value       = aws_instance.frontend.private_ip
}

output "frontend_url" {
  description = "URL of the frontend application"
  value       = "http://${aws_instance.frontend.public_ip}:8080"
}

output "s3_bucket_name" {
  description = "Name of the images S3 bucket"
  value       = aws_s3_bucket.images.id
}

output "s3_bucket_arn" {
  description = "ARN of the images S3 bucket"
  value       = aws_s3_bucket.images.arn
}

output "backend_role_arn" {
  description = "IAM role ARN assumed by the backend EC2 instance"
  value       = data.aws_iam_role.backend_role.arn
}

output "backend_instance_profile_name" {
  description = "IAM instance profile name attached to the backend EC2 instance"
  value       = data.aws_iam_instance_profile.backend_profile.name
}

output "pos_service_lambda_arn" {
  description = "ARN of the POS Service Lambda function"
  value       = aws_lambda_function.pos_service.arn
}

output "pos_service_lambda_name" {
  description = "Name of the POS Service Lambda function"
  value       = aws_lambda_function.pos_service.function_name
}

output "pos_api_endpoint" {
  description = "API Gateway endpoint URL for POS Service"
  value       = aws_apigatewayv2_api.pos_api.api_endpoint
}

output "pos_api_full_url" {
  description = "Full URL to test POS Service health endpoint"
  value       = "${aws_apigatewayv2_api.pos_api.api_endpoint}/health"
}
