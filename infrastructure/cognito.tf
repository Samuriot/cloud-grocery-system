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

locals {
  # Prefer explicit base URL; otherwise derive from the employee frontend EIP (HTTPS on port 5174 via Vite basicSsl)
  employee_frontend_base_url = trim(var.employee_frontend_base_url, "/")
  employee_frontend_host_url = local.employee_frontend_base_url != "" ? local.employee_frontend_base_url : (aws_eip.employee_frontend.public_ip != "" ? "https://${aws_eip.employee_frontend.public_ip}:5174" : "")

  employee_callback_derived = local.employee_frontend_host_url == "" ? [] : ["${local.employee_frontend_host_url}/callback"]
  employee_logout_derived   = local.employee_frontend_host_url == "" ? [] : ["${local.employee_frontend_host_url}/login", local.employee_frontend_host_url]

  employee_callback_urls = distinct(compact(concat(var.cognito_callback_urls, local.employee_callback_derived)))
  employee_logout_urls   = distinct(compact(concat(var.cognito_logout_urls, local.employee_logout_derived)))
}

resource "aws_cognito_user_pool_client" "employee_client" {
  name         = "${var.app_name}-employee-client"
  user_pool_id = aws_cognito_user_pool.employee_pool.id

  # Use implicit flow for SPA
  allowed_oauth_flows             = ["implicit"]
  allowed_oauth_scopes            = ["openid", "email", "profile"]
  allowed_oauth_flows_user_pool_client = true
  callback_urls                   = local.employee_callback_urls
  logout_urls                     = local.employee_logout_urls
  supported_identity_providers    = ["COGNITO"]
  prevent_user_existence_errors   = "ENABLED"

  lifecycle {
    precondition {
      condition     = length(local.employee_callback_urls) > 0
      error_message = "Set employee_frontend_base_url or cognito_callback_urls to a non-localhost https URL; Cognito rejects http callbacks."
    }

    precondition {
      condition     = length(local.employee_logout_urls) > 0
      error_message = "Set employee_frontend_base_url or cognito_logout_urls to a non-localhost https URL; Cognito rejects http logout URLs."
    }
  }
}

# Optional hosted UI domain (needs to be globally unique)
resource "aws_cognito_user_pool_domain" "employee_domain" {
  # Use provided prefix if set; otherwise derive a reasonably unique prefix using app name and account ID.
  domain       = var.cognito_domain_prefix != "" ? var.cognito_domain_prefix : "${var.app_name}-${data.aws_caller_identity.current.account_id}"
  user_pool_id = aws_cognito_user_pool.employee_pool.id
}

output "cognito_user_pool_id" { value = aws_cognito_user_pool.employee_pool.id }
output "cognito_user_pool_client_id" { value = aws_cognito_user_pool_client.employee_client.id }
output "cognito_domain" { value = aws_cognito_user_pool_domain.employee_domain.domain }