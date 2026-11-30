terraform {
  required_version = ">= 1.5.0"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = ">= 5.0.0"
    }
  }
}

# Configure the AWS provider — credentials are picked up automatically from
# environment variables, ~/.aws/credentials, or the instance metadata service.
# Optionally set a specific profile:
#   provider "aws" { profile = "my-management-account" }
provider "aws" {
  region = var.deployment_region
}

data "aws_caller_identity" "current" {}
