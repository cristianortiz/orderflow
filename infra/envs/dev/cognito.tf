resource "aws_cognito_user_pool" "orders" {
  name = "orderflow-dev-users"

  password_policy {
    minimum_length                   = 12
    require_lowercase                = true
    require_numbers                  = true
    require_symbols                  = true
    require_uppercase                = true
    temporary_password_validity_days = 7
  }
}

resource "aws_cognito_user_pool_client" "orders_api" {
  name         = "orderflow-dev-orders-api"
  user_pool_id = aws_cognito_user_pool.orders.id

  // un cliente público no puede proteger un secret que estaría incluido en una app o en un script
  generate_secret = false

  explicit_auth_flows = [
    "ALLOW_USER_PASSWORD_AUTH",
    "ALLOW_REFRESH_TOKEN_AUTH",
  ]

  prevent_user_existence_errors = "ENABLED"
}