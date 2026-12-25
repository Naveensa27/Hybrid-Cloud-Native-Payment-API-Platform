# backend.tf
terraform {
  backend "s3" {
    bucket         = "naveen-2026-tf-state-bucket"
    key            = "payment-api/terraform.tfstate"
    region         = "us-east-1"
    use_lockfile   = true
    encrypt        = true
  }
}