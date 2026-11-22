# backend.tf
terraform {
  backend "s3" {
    bucket         = "your-name-tf-state-bucket"
    key            = "payment-api/terraform.tfstate"
    region         = "us-east-1"
    dynamodb_table = "terraform-locks"
    encrypt        = true
  }
}