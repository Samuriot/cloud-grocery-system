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
# API Gateway (REST API with API Key)
#############################################

# REST API Gateway with proxy-style routing
resource "aws_api_gateway_rest_api" "pos_api" {
  name        = "${var.app_name}-pos-api"
  description = "API Gateway for POS Service (REST with API key)"

  endpoint_configuration {
    types = ["REGIONAL"]
  }

  # Enable CORS for all resources via binary passthrough
  binary_media_types = ["*/*"]

  tags = {
    Name = "${var.app_name}-pos-api"
  }
}

# Proxy resource to forward all paths to Lambda
resource "aws_api_gateway_resource" "pos_proxy" {
  rest_api_id = aws_api_gateway_rest_api.pos_api.id
  parent_id   = aws_api_gateway_rest_api.pos_api.root_resource_id
  path_part   = "{proxy+}"
}

# ANY method on the root ("/") requires API key
resource "aws_api_gateway_method" "pos_root_any" {
  rest_api_id   = aws_api_gateway_rest_api.pos_api.id
  resource_id   = aws_api_gateway_rest_api.pos_api.root_resource_id
  http_method   = "ANY"
  authorization = "NONE"
  api_key_required = true
}

# OPTIONS on root for CORS preflight
resource "aws_api_gateway_method" "pos_root_options" {
  rest_api_id   = aws_api_gateway_rest_api.pos_api.id
  resource_id   = aws_api_gateway_rest_api.pos_api.root_resource_id
  http_method   = "OPTIONS"
  authorization = "NONE"
}

# ANY method on /{proxy+} requires API key
resource "aws_api_gateway_method" "pos_proxy_any" {
  rest_api_id   = aws_api_gateway_rest_api.pos_api.id
  resource_id   = aws_api_gateway_resource.pos_proxy.id
  http_method   = "ANY"
  authorization = "NONE"
  api_key_required = true
}

# OPTIONS on /{proxy+} for CORS preflight
resource "aws_api_gateway_method" "pos_proxy_options" {
  rest_api_id   = aws_api_gateway_rest_api.pos_api.id
  resource_id   = aws_api_gateway_resource.pos_proxy.id
  http_method   = "OPTIONS"
  authorization = "NONE"
}

# Lambda proxy integration for root
resource "aws_api_gateway_integration" "pos_root" {
  rest_api_id = aws_api_gateway_rest_api.pos_api.id
  resource_id = aws_api_gateway_rest_api.pos_api.root_resource_id
  http_method = aws_api_gateway_method.pos_root_any.http_method

  integration_http_method = "POST"
  type                    = "AWS_PROXY"
  uri                     = "arn:aws:apigateway:${var.aws_region}:lambda:path/2015-03-31/functions/${aws_lambda_function.pos_service.arn}/invocations"
}

# Mock integration for root OPTIONS
resource "aws_api_gateway_integration" "pos_root_options" {
  rest_api_id = aws_api_gateway_rest_api.pos_api.id
  resource_id = aws_api_gateway_rest_api.pos_api.root_resource_id
  http_method = aws_api_gateway_method.pos_root_options.http_method

  type             = "MOCK"
  request_templates = {
    "application/json" = "{\"statusCode\":200}"
  }
}

# Lambda proxy integration for /{proxy+}
resource "aws_api_gateway_integration" "pos_proxy" {
  rest_api_id = aws_api_gateway_rest_api.pos_api.id
  resource_id = aws_api_gateway_resource.pos_proxy.id
  http_method = aws_api_gateway_method.pos_proxy_any.http_method

  integration_http_method = "POST"
  type                    = "AWS_PROXY"
  uri                     = "arn:aws:apigateway:${var.aws_region}:lambda:path/2015-03-31/functions/${aws_lambda_function.pos_service.arn}/invocations"
}

# Mock integration for /{proxy+} OPTIONS
resource "aws_api_gateway_integration" "pos_proxy_options" {
  rest_api_id = aws_api_gateway_rest_api.pos_api.id
  resource_id = aws_api_gateway_resource.pos_proxy.id
  http_method = aws_api_gateway_method.pos_proxy_options.http_method

  type             = "MOCK"
  request_templates = {
    "application/json" = "{\"statusCode\":200}"
  }
}

# Method responses for OPTIONS (root)
resource "aws_api_gateway_method_response" "pos_root_options" {
  rest_api_id = aws_api_gateway_rest_api.pos_api.id
  resource_id = aws_api_gateway_rest_api.pos_api.root_resource_id
  http_method = aws_api_gateway_method.pos_root_options.http_method
  status_code = "200"

  response_parameters = {
    "method.response.header.Access-Control-Allow-Origin"  = true
    "method.response.header.Access-Control-Allow-Headers" = true
    "method.response.header.Access-Control-Allow-Methods" = true
  }

  response_models = {
    "application/json" = "Empty"
  }
}

# Integration response for OPTIONS (root)
resource "aws_api_gateway_integration_response" "pos_root_options" {
  rest_api_id = aws_api_gateway_rest_api.pos_api.id
  resource_id = aws_api_gateway_rest_api.pos_api.root_resource_id
  http_method = aws_api_gateway_method.pos_root_options.http_method
  status_code = aws_api_gateway_method_response.pos_root_options.status_code

  response_parameters = {
    "method.response.header.Access-Control-Allow-Origin"  = "'*'"
    "method.response.header.Access-Control-Allow-Headers" = "'*'"
    "method.response.header.Access-Control-Allow-Methods" = "'GET,POST,PUT,DELETE,OPTIONS'"
  }
}

# Method responses for OPTIONS (/proxy)
resource "aws_api_gateway_method_response" "pos_proxy_options" {
  rest_api_id = aws_api_gateway_rest_api.pos_api.id
  resource_id = aws_api_gateway_resource.pos_proxy.id
  http_method = aws_api_gateway_method.pos_proxy_options.http_method
  status_code = "200"

  response_parameters = {
    "method.response.header.Access-Control-Allow-Origin"  = true
    "method.response.header.Access-Control-Allow-Headers" = true
    "method.response.header.Access-Control-Allow-Methods" = true
  }

  response_models = {
    "application/json" = "Empty"
  }
}

# Integration response for OPTIONS (/proxy)
resource "aws_api_gateway_integration_response" "pos_proxy_options" {
  rest_api_id = aws_api_gateway_rest_api.pos_api.id
  resource_id = aws_api_gateway_resource.pos_proxy.id
  http_method = aws_api_gateway_method.pos_proxy_options.http_method
  status_code = aws_api_gateway_method_response.pos_proxy_options.status_code

  response_parameters = {
    "method.response.header.Access-Control-Allow-Origin"  = "'*'"
    "method.response.header.Access-Control-Allow-Headers" = "'*'"
    "method.response.header.Access-Control-Allow-Methods" = "'GET,POST,PUT,DELETE,OPTIONS'"
  }
}

# Deployment and stage
resource "aws_api_gateway_deployment" "pos_api" {
  rest_api_id = aws_api_gateway_rest_api.pos_api.id

  triggers = {
    redeploy = sha1(jsonencode({
      root_method  = aws_api_gateway_method.pos_root_any.id
      proxy_method = aws_api_gateway_method.pos_proxy_any.id
      root_integ   = aws_api_gateway_integration.pos_root.id
      proxy_integ  = aws_api_gateway_integration.pos_proxy.id
      root_options_method = aws_api_gateway_method.pos_root_options.id
      proxy_options_method = aws_api_gateway_method.pos_proxy_options.id
      root_options_integration = aws_api_gateway_integration.pos_root_options.id
      proxy_options_integration = aws_api_gateway_integration.pos_proxy_options.id
      root_options_response = aws_api_gateway_method_response.pos_root_options.id
      proxy_options_response = aws_api_gateway_method_response.pos_proxy_options.id
    }))
  }

  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_api_gateway_stage" "pos_stage" {
  rest_api_id   = aws_api_gateway_rest_api.pos_api.id
  deployment_id = aws_api_gateway_deployment.pos_api.id
  stage_name    = "prod"

  tags = {
    Name = "${var.app_name}-pos-stage"
  }
}

# Usage plan with API key requirement
resource "aws_api_gateway_usage_plan" "pos_usage_plan" {
  name = "${var.app_name}-pos-usage-plan"

  throttle_settings {
    burst_limit = 100
    rate_limit  = 50
  }

  api_stages {
    api_id = aws_api_gateway_rest_api.pos_api.id
    stage  = aws_api_gateway_stage.pos_stage.stage_name
  }
}

# API key (value generated by API Gateway; not stored in Terraform outputs)
resource "aws_api_gateway_api_key" "pos_api_key" {
  name        = "${var.app_name}-pos-api-key"
  enabled     = true
  description = "API key for POS REST API"
}

resource "aws_api_gateway_usage_plan_key" "pos_usage_plan_key" {
  key_id        = aws_api_gateway_api_key.pos_api_key.id
  key_type      = "API_KEY"
  usage_plan_id = aws_api_gateway_usage_plan.pos_usage_plan.id
}

# Lambda Permission for API Gateway
resource "aws_lambda_permission" "api_gateway" {
  statement_id  = "AllowAPIGatewayInvoke"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.pos_service.function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_api_gateway_rest_api.pos_api.execution_arn}/*/*"
}

#############################################
# Report Generator Lambda
#############################################

resource "aws_lambda_layer_version" "report_service_deps" {
  filename            = "${path.module}/../report_service/report_service_layer.zip"
  layer_name          = "${var.app_name}-report-service-deps"
  source_code_hash    = filebase64sha256("${path.module}/../report_service/report_service_layer.zip")
  compatible_runtimes = ["python3.11"]
}

resource "aws_lambda_function" "report_generator" {
  filename         = "${path.module}/../report_service/report_service.zip"
  function_name    = "${var.app_name}-report-generator"
  role             = data.aws_iam_role.backend_role.arn
  handler          = "main.handler"
  source_code_hash = filebase64sha256("${path.module}/../report_service/report_service.zip")
  runtime          = "python3.11"
  timeout          = 300
  memory_size      = 512
  layers           = [aws_lambda_layer_version.report_service_deps.arn]

  environment {
    variables = {
      REPORTS_BUCKET = aws_s3_bucket.reports.id
      ENVIRONMENT    = "production"
    }
  }

  tags = { Name = "${var.app_name}-report-generator" }
}

resource "aws_cloudwatch_log_group" "report_generator" {
  name              = "/aws/lambda/${aws_lambda_function.report_generator.function_name}"
  retention_in_days = 7
  tags              = { Name = "${var.app_name}-report-logs" }
}

# EventBridge rule — fires every minute to check for due report schedules
resource "aws_cloudwatch_event_rule" "report_generator_schedule" {
  name                = "${var.app_name}-report-generator-schedule"
  description         = "Triggers report generator Lambda every minute"
  schedule_expression = "rate(1 minute)"
  tags                = { Name = "${var.app_name}-report-schedule" }
}

resource "aws_cloudwatch_event_target" "report_generator_target" {
  rule = aws_cloudwatch_event_rule.report_generator_schedule.name
  arn  = aws_lambda_function.report_generator.arn
}

resource "aws_lambda_permission" "eventbridge_report_generator" {
  statement_id  = "AllowEventBridgeInvoke"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.report_generator.function_name
  principal     = "events.amazonaws.com"
  source_arn    = aws_cloudwatch_event_rule.report_generator_schedule.arn
}
