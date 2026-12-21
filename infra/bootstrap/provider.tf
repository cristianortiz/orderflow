provider "aws" {
  profile = "orderflow"
  region  = var.aws_region

  default_tags {
    tags = {
      Project     = "orderflow"
      Environment = "shared"
      ManagedBy   = "terraform"
    }
  }
}
