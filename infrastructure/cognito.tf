resource "aws_cognito_user_pool" "employee_pool" {
  name = "${var.app_name}-employees"

  username_attributes = ["email"] # or remove this and use usernames; pick one
  auto_verified_attributes = ["email"]

  admin_create_user_config {
    allow_admin_create_user_only = true # disables self-signup
  }

  password_policy {
    minimum_length    = 12
    require_lowercase = true
    require_uppercase = true
    require_numbers   = true
    require_symbols   = true
  }

  schema {
    name                = "email"
    attribute_data_type = "String"
    required            = true
    mutable             = true
  }
}

resource "aws_cognito_user_pool_client" "employee_client" {
  name         = "${var.app_name}-employee-client"
  user_pool_id = aws_cognito_user_pool.employee_pool.id

  # Use implicit flow for SPA
  allowed_oauth_flows             = ["implicit"]
  allowed_oauth_scopes            = ["openid", "email", "profile"]
  allowed_oauth_flows_user_pool_client = true
  callback_urls                   = var.cognito_callback_urls   # e.g., ["http://localhost:5174/callback"]
  logout_urls                     = var.cognito_logout_urls     # e.g., ["http://localhost:5174/login"]
  supported_identity_providers    = ["COGNITO"]
  prevent_user_existence_errors   = "ENABLED"
}

# Optional hosted UI domain (needs to be globally unique)
resource "aws_cognito_user_pool_domain" "employee_domain" {
  domain       = var.cognito_domain_prefix
  user_pool_id = aws_cognito_user_pool.employee_pool.id
}

output "cognito_user_pool_id" { value = aws_cognito_user_pool.employee_pool.id }
output "cognito_user_pool_client_id" { value = aws_cognito_user_pool_client.employee_client.id }
output "cognito_domain" { value = aws_cognito_user_pool_domain.employee_domain.domain }