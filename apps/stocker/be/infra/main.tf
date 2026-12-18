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

locals {
  # Resource naming: "<project>-<subproject>-<resource>-<environment>",
  # e.g. g2c-stocker-api-dev. Project is the monorepo/brand (g2c);
  # SubProject is this app (stocker). Both come from var.tags.
  name_prefix = "${var.tags["Project"]}-${var.tags["SubProject"]}"
}

# The GitHub OIDC provider already exists in the account (created by trama).
data "aws_iam_openid_connect_provider" "github" {
  url = "https://token.actions.githubusercontent.com"
}
