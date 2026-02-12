#############################################
# Lambda Layer for Dependencies
#############################################

# Lambda Layer with all Python dependencies
resource "aws_lambda_layer_version" "pos_service_deps" {
  filename            = "${path.module}/../pos_service/pos_service_layer.zip"
  layer_name          = "${var.app_name}-pos-service-deps"
  source_code_hash    = filebase64sha256("${path.module}/../pos_service/pos_service_layer.zip")
  compatible_runtimes = ["python3.11"]
}

#############################################
# Lambda Function for POS Service
#############################################

# Lambda Function
resource "aws_lambda_function" "pos_service" {
  filename         = "${path.module}/../pos_service/pos_service.zip"
  function_name    = "${var.app_name}-pos-service"
  role            = data.aws_iam_role.backend_role.arn
  handler         = "main.handler"
  source_code_hash = filebase64sha256("${path.module}/../pos_service/pos_service.zip")
  runtime         = "python3.11"
  timeout         = 30
  memory_size     = 512
  
  # Attach the dependencies layer
  layers = [aws_lambda_layer_version.pos_service_deps.arn]

  environment {
    variables = {
      ENVIRONMENT = "production"
    }
  }

  tags = {
    Name = "${var.app_name}-pos-service"
  }
}

# CloudWatch Log Group for Lambda
resource "aws_cloudwatch_log_group" "pos_service" {
  name              = "/aws/lambda/${aws_lambda_function.pos_service.function_name}"
  retention_in_days = 7

  tags = {
    Name = "${var.app_name}-pos-logs"
  }
}

#############################################
# API Gateway (HTTP API)
#############################################

# HTTP API Gateway
resource "aws_apigatewayv2_api" "pos_api" {
  name          = "${var.app_name}-pos-api"
  protocol_type = "HTTP"
  description   = "API Gateway for POS Service"

  cors_configuration {
    allow_origins = ["*"]
    allow_methods = ["GET", "POST", "PUT", "DELETE", "OPTIONS"]
    allow_headers = ["*"]
    max_age       = 300
  }

  tags = {
    Name = "${var.app_name}-pos-api"
  }
}

# Lambda Integration
resource "aws_apigatewayv2_integration" "pos_integration" {
  api_id           = aws_apigatewayv2_api.pos_api.id
  integration_type = "AWS_PROXY"
  integration_uri  = aws_lambda_function.pos_service.invoke_arn
  
  payload_format_version = "2.0"
}

# Default Route (catch-all)
resource "aws_apigatewayv2_route" "pos_route" {
  api_id    = aws_apigatewayv2_api.pos_api.id
  route_key = "$default"
  target    = "integrations/${aws_apigatewayv2_integration.pos_integration.id}"
}

# Stage
resource "aws_apigatewayv2_stage" "pos_stage" {
  api_id      = aws_apigatewayv2_api.pos_api.id
  name        = "$default"
  auto_deploy = true

  default_route_settings {
    throttling_burst_limit = 100
    throttling_rate_limit  = 50
  }

  tags = {
    Name = "${var.app_name}-pos-stage"
  }
}

# Lambda Permission for API Gateway
resource "aws_lambda_permission" "api_gateway" {
  statement_id  = "AllowAPIGatewayInvoke"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.pos_service.function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_apigatewayv2_api.pos_api.execution_arn}/*/*"
}
