# Gestionado explícitamente para fijar la retención y evitar logs indefinidos.
resource "aws_cloudwatch_log_group" "orders_api" {
  name              = "/aws/lambda/orderflow-dev-orders-api"
  retention_in_days = 7
}

# El runtime personalizado de AL2023 espera un ejecutable llamado `bootstrap`;
# el artefacto debe incluirlo en la raíz del ZIP y compilarse para ARM64.
resource "aws_lambda_function" "orders_api" {
  function_name = "orderflow-dev-orders-api"
  role          = aws_iam_role.orders_api.arn
  runtime       = "provided.al2023"
  handler       = "bootstrap"
  architectures = ["arm64"]

  filename = "${path.module}/dist/orders-api.zip"
  # Cambiar el contenido del ZIP actualiza el código incluso si la ruta no cambia.
  source_code_hash = filebase64sha256("${path.module}/dist/orders-api.zip")

  # La memoria también determina la CPU disponible; comparar estos valores
  # requiere varias invocaciones y separar arranques fríos de ejecuciones cálidas.
  memory_size = 128
  timeout     = 10

  # Crea primero los permisos de logs, el log group y los permisos de DynamoDB para que estén listos al
  # inicializar la función.
  depends_on = [
    aws_iam_role_policy_attachment.orders_api_basic_execution,
    aws_cloudwatch_log_group.orders_api,
    aws_iam_role_policy.orders_api_dynamodb,
  ]
  environment {
    variables = {
      ORDERS_TABLE_NAME = aws_dynamodb_table.orders.name
    }
  }
}
