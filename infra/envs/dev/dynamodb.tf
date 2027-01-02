// Tabla DynamoDB para la API de órdenes del entorno dev.
resource "aws_dynamodb_table" "orders" {
  name         = "orderflow-dev-orders"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "PK" // Clave primaria de la tabla.
  range_key    = "SK" // Clave de rango de la tabla.

  //
  attribute {
    name = "PK"
    type = "S"
  }

  attribute {
    name = "SK"
    type = "S"
  }

  ttl {
    attribute_name = "expiresAt"
    enabled        = true
  }
}

output "orders_table_name" {
  description = "Nombre de la tabla DynamoDB del entorno dev."
  value       = aws_dynamodb_table.orders.name
}