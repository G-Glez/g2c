terraform {
  required_version = ">= 1.9"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
    archive = {
      source  = "hashicorp/archive"
      version = "~> 2.0"
    }
  }

  backend "s3" {
    bucket = "terraform-infra-211125667058"
    region = "eu-west-1"
  }
}

provider "aws" {
  region = var.aws_region
}

# The GitHub OIDC provider already exists in the account (created by trama).
data "aws_iam_openid_connect_provider" "github" {
  url = "https://token.actions.githubusercontent.com"
}
