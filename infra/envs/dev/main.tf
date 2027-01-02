# Lee la cuenta AWS usada por el provider; no crea recursos.
data "aws_caller_identity" "current" {}

# Muestra la cuenta en el plan para comprobar el destino antes de aplicar.
output "aws_account_id" {
  value = data.aws_caller_identity.current.account_id
}
# Esta trust policy define quién puede asumir el rol; no concede permisos de
# aplicación. Solo el servicio Lambda puede asumir este rol de ejecución.
data "aws_iam_policy_document" "orders_api_trust" {
  statement {
    effect  = "Allow"
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }
  }
}
# Rol dedicado a orders-api para mantener sus permisos aislados de otras funciones.
resource "aws_iam_role" "orders_api" {
  name               = "orderflow-dev-orders-api-execution"
  assume_role_policy = data.aws_iam_policy_document.orders_api_trust.json
}

# La política administrada permite crear streams y escribir logs en CloudWatch;
# no otorga acceso a DynamoDB, S3 ni otros recursos de la aplicación.
resource "aws_iam_role_policy_attachment" "orders_api_basic_execution" {
  role       = aws_iam_role.orders_api.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}
