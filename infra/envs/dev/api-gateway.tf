# La API y Cognito deben construir el issuer con la misma región del provider.
data "aws_region" "current" {}

# Punto de entrada HTTP del capstone: API Gateway enruta las solicitudes a Lambda.
resource "aws_apigatewayv2_api" "orders" {
  name          = "orderflow-dev-orders"
  protocol_type = "HTTP"

  # CORS lo aplica el navegador; no autentica ni reemplaza el JWT authorizer.
  cors_configuration {
    # Headers que el navegador puede enviar al hacer POST/GET.
    allow_headers = ["authorization", "content-type"]
    # OPTIONS permite la comprobación previa (preflight) del navegador.
    allow_methods = ["GET", "POST", "OPTIONS"]
    # Origen local permitido para el laboratorio; no usar "*" por comodidad.
    allow_origins = ["http://localhost:3000"]
    # El navegador puede reutilizar el resultado del preflight por 5 minutos.
    max_age = 300
  }
}

# API Gateway valida el bearer token antes de invocar la integración Lambda.
resource "aws_apigatewayv2_authorizer" "cognito" {
  api_id          = aws_apigatewayv2_api.orders.id
  name            = "orderflow-dev-cognito-jwt"
  authorizer_type = "JWT"
  # El JWT se recibe en el header Authorization: Bearer <token>.
  identity_sources = ["$request.header.Authorization"]

  jwt_configuration {
    # Acepta tokens emitidos para este app client del User Pool.
    audience = [aws_cognito_user_pool_client.orders_api.id]
    # Debe coincidir exactamente con el claim iss del JWT de este User Pool.
    issuer = "https://cognito-idp.${data.aws_region.current.region}.amazonaws.com/${aws_cognito_user_pool.orders.id}"
  }
}

# Adaptador HTTP API -> Lambda. El payload 2.0 corresponde a los tipos
# APIGatewayV2HTTPRequest/APIGatewayV2HTTPResponse usados por el handler Go.
resource "aws_apigatewayv2_integration" "orders_api" {
  api_id           = aws_apigatewayv2_api.orders.id
  integration_type = "AWS_PROXY"
  # invoke_arn es el destino invocable de Lambda, no su ARN de ejecución IAM.
  integration_uri = aws_lambda_function.orders_api.invoke_arn
  # API Gateway invoca Lambda usando POST internamente, sin importar el verbo HTTP.
  integration_method     = "POST"
  payload_format_version = "2.0"
}

# Cada route_key combina el método y path HTTP que ve el cliente.
resource "aws_apigatewayv2_route" "create_order" {
  api_id    = aws_apigatewayv2_api.orders.id
  route_key = "POST /orders"
  # Envía esta ruta a la integración compartida con GET.
  target = "integrations/${aws_apigatewayv2_integration.orders_api.id}"
  # No se invoca Lambda si API Gateway no valida primero el JWT.
  authorization_type = "JWT"
  authorizer_id      = aws_apigatewayv2_authorizer.cognito.id
}

# {id} es un parámetro de ruta que el handler recibe en PathParameters["id"].
resource "aws_apigatewayv2_route" "get_order" {
  api_id             = aws_apigatewayv2_api.orders.id
  route_key          = "GET /orders/{id}"
  target             = "integrations/${aws_apigatewayv2_integration.orders_api.id}"
  authorization_type = "JWT"
  authorizer_id      = aws_apigatewayv2_authorizer.cognito.id
}

# El stage $default usa la URL base de la API, sin añadir /dev u otro prefijo.
resource "aws_apigatewayv2_stage" "default" {
  api_id = aws_apigatewayv2_api.orders.id
  name   = "$default"
  # Publica automáticamente cambios de rutas e integración en este stage.
  auto_deploy = true
}

# Permiso basado en recurso: API Gateway puede invocar Lambda solo en POST /orders.
resource "aws_lambda_permission" "allow_http_api_create_order" {
  statement_id  = "AllowHttpApiCreateOrder"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.orders_api.function_name
  principal     = "apigateway.amazonaws.com"
  # Limita el permiso a este API, cualquier stage y esta ruta/método concretos.
  source_arn = "${aws_apigatewayv2_api.orders.execution_arn}/*/POST/orders"
}

# Permiso independiente y acotado para GET /orders/{id}; no amplía el rol Lambda.
resource "aws_lambda_permission" "allow_http_api_get_order" {
  statement_id  = "AllowHttpApiGetOrder"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.orders_api.function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_apigatewayv2_api.orders.execution_arn}/*/GET/orders/*"
}

# Outputs de configuración para pruebas locales; ninguno contiene credenciales.
output "orders_api_url" {
  description = "Invoke URL del stage $default de la HTTP API."
  value       = aws_apigatewayv2_stage.default.invoke_url
}

# Útil para verificar el claim iss esperado; el issuer no es un secreto.
output "cognito_issuer" {
  description = "Issuer que debe coincidir con el claim iss del JWT."
  value       = aws_apigatewayv2_authorizer.cognito.jwt_configuration[0].issuer
}

# El client ID se usa como audience del authorizer; no equivale a un client secret.
output "cognito_client_id" {
  description = "Audience/client_id esperado por el JWT authorizer."
  value       = aws_cognito_user_pool_client.orders_api.id
}