terraform {
  backend "s3" {
    bucket       = "orderflow-tfstate-us-east2-xcv2926xzy"
    key          = "orderflow/dev/terraform.tfstate"
    region       = "us-east-2"
    encrypt      = true
    use_lockfile = true
  }
}
