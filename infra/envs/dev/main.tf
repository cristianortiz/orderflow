# Lee la cuenta AWS usada por el provider; no crea recursos.
data "aws_caller_identity" "current" {}

# Muestra la cuenta en el plan para comprobar el destino antes de aplicar.
output "aws_account_id" {
  value = data.aws_caller_identity.current.account_id
}

# La trust policy define quien puede asumir el rol, no los permisos del rol.
# Esta politica permite que el servicio Lambda asuma el rol al ejecutar una funcion.
data "aws_iam_policy_document" "lambda_trust" {
  statement {
    effect  = "Allow"
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }
  }
}

# Rol de ejecucion de ejemplo. Por si solo no otorga acceso a otros servicios AWS.
resource "aws_iam_role" "lambda_hello" {
  name               = "orderflow-terraform-lambda-hello"
  assume_role_policy = data.aws_iam_policy_document.lambda_trust.json
}

# Permite a la Lambda escribir sus logs basicos en CloudWatch Logs.
# No concede acceso a DynamoDB, S3 ni a otros recursos de la aplicacion.
resource "aws_iam_role_policy_attachment" "lambda_basic_execution" {
  role       = aws_iam_role.lambda_hello.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}