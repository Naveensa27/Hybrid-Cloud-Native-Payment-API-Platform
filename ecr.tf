resource "aws_ecr_repository" "payment_api" {
  name                 = "payment-api"
  image_tag_mutability = "MUTABLE"
  force_delete         = true # Allows terraform destroy to delete the repo even if it contains images

  image_scanning_configuration {
    scan_on_push = true
  }

  tags = {
    Name = "payment-api-ecr"
  }
}

output "ecr_repository_url" {
  value = aws_ecr_repository.payment_api.repository_url
}