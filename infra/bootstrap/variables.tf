variable "aws_region" {
  description = "AWS region where the Terraform state bucket will be created."
  type        = string
}

variable "state_bucket_name" {
  description = "Globally unique S3 bucket name dedicated to Terraform state."
  type        = string

  validation {
    condition = (
      length(var.state_bucket_name) >= 3 &&
      length(var.state_bucket_name) <= 63 &&
      can(regex("^[a-z0-9][a-z0-9-]*[a-z0-9]$", var.state_bucket_name))
    )
    error_message = "Use a 3-63 character S3 bucket name containing lowercase letters, numbers, and hyphens, beginning and ending with a letter or number."
  }
}
