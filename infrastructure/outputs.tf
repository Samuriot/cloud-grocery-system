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
  value       = "http://${aws_eip.backend.public_ip}:3000"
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
  value       = "http://${aws_eip.frontend.public_ip}:8080"
}

output "employee_frontend_public_ip" {
  description = "Public IP address of the employee frontend instance"
  value       = coalesce(try(aws_eip.employee_frontend.public_ip, null), aws_instance.employee_frontend.public_ip)
}

output "employee_frontend_private_ip" {
  description = "Private IP address of the employee frontend instance"
  value       = aws_instance.employee_frontend.private_ip
}

output "employee_frontend_url" {
  description = "URL of the employee frontend application"
  value       = "https://${aws_eip.employee_frontend.public_ip}:5174"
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
  value       = "https://${aws_api_gateway_rest_api.pos_api.id}.execute-api.${var.aws_region}.amazonaws.com/${aws_api_gateway_stage.pos_stage.stage_name}"
}

output "pos_api_full_url" {
  description = "Full URL to test POS Service health endpoint"
  value       = "https://${aws_api_gateway_rest_api.pos_api.id}.execute-api.${var.aws_region}.amazonaws.com/${aws_api_gateway_stage.pos_stage.stage_name}/health"
}

output "pos_api_key_id" {
  description = "ID of the generated API key (value must be retrieved via AWS CLI or console)"
  value       = aws_api_gateway_api_key.pos_api_key.id
}

output "aws_region" {
  description = "AWS region in use"
  value       = var.aws_region
}

output "cognito_callback_url" {
  description = "Primary Cognito callback URL"
  value       = try(local.employee_callback_urls[0], "")
}

output "cognito_logout_url" {
  description = "Primary Cognito logout URL"
  value       = try(local.employee_logout_urls[0], "")
}

output "employee_frontend_host_url" {
  description = "Derived HTTPS host for employee frontend (nip.io when base URL is not provided)"
  value       = local.employee_frontend_host_url
}

output "cognito_hosted_ui_domain" {
  description = "Fully-qualified Cognito hosted UI domain"
  value       = "${aws_cognito_user_pool_domain.employee_domain.domain}.auth.${var.aws_region}.amazoncognito.com"
}

output "reports_bucket_name" {
  description = "S3 bucket for generated report CSV files"
  value       = aws_s3_bucket.reports.id
}

output "report_generator_lambda_name" {
  description = "Name of the report generator Lambda function"
  value       = aws_lambda_function.report_generator.function_name
}
