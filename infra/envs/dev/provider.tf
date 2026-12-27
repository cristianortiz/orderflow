provider "aws" {
  profile = "orderflow"
  region  = "us-east-2"

  default_tags {
    tags = {
      Project     = "orderflow"
      Environment = "dev"
      ManagedBy   = "terraform"
    }
  }
}