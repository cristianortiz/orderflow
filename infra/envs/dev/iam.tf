// Permisos de DynamoDB para la API de órdenes.
data "aws_iam_policy_document" "orders_api_dynamodb" {
  // Permite a la API de órdenes leer y escribir en la tabla DynamoDB correspondiente.
  statement {
    sid    = "ReadAndWriteOrdersTable"
    effect = "Allow"
    actions = [
      "dynamodb:GetItem",
      "dynamodb:PutItem",
      "dynamodb:Query",
    ]
    // Aplica a la tabla de órdenes específica.
    resources = [
      aws_dynamodb_table.orders.arn,
    ]
  }
}
// Asocia la política de permisos de DynamoDB con el rol de la API de órdenes.
resource "aws_iam_role_policy" "orders_api_dynamodb" {
  name   = "orderflow-dev-orders-api-dynamodb"
  role   = aws_iam_role.orders_api.id
  policy = data.aws_iam_policy_document.orders_api_dynamodb.json
}