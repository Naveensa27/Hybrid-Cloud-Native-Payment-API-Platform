# Hybrid Cloud-Native Payment API Platform

A cloud-native payment API demonstration deployed on Amazon EKS. The application is a Go HTTP service packaged in a distroless container, deployed with Kubernetes, provisioned with Terraform, and continuously built and deployed to Amazon ECR with GitHub Actions.

> This repository describes infrastructure for a private EKS node network, but some environment-specific files (such as the Ansible inventory and Nginx template) must be supplied before all components are operational.

## Architecture

```text
GitHub Actions
      |
      | OIDC assumes an AWS IAM role
      v
Amazon ECR --> Kubernetes Deployment (3 replicas)
                       |
                       v
                payment-api Service
                       |
                       v
                  EKS worker nodes
                       |
                  NAT Gateway
                       |
                   Internet
```

The infrastructure is organized as follows:

- **Amazon VPC:** `10.0.0.0/16` with two public and two private subnets across `us-east-1a` and `us-east-1b`.
- **Amazon EKS:** Private-subnet managed worker nodes in cluster `payment-api-cluster`, Kubernetes 1.35, on-demand `c7i-flex.large` instances.
- **NAT Gateway:** Provides controlled outbound internet access for private nodes.
- **Go API:** A stateless HTTP service listening on port `8080`.
- **Amazon ECR:** Stores immutable, commit-tagged application images.
- **GitHub Actions:** Authenticates to AWS through OIDC and deploys Kubernetes manifests.
- **Kubernetes:** Runs three replicas with rolling updates, resource limits, and health probes.
- **Ansible:** Intended to configure an EC2-hosted Nginx reverse-proxy gateway. Its inventory, Nginx template, and vault-backed values are not included in this repository yet.

## API Endpoints

| Method | Path | Description | Example response |
|---|---|---|---|
| `GET` | `/` | Service status | `Payment API Platform is running` |
| `GET` | `/payment` | Example payment operation | `Payment API v1: Transaction Processed Successfully` |
| `GET` | `/healthz` | Kubernetes liveness probe | `ok` |
| `GET` | `/ready` | Kubernetes readiness probe | `ready` |

All endpoints return plain text and are served on port `8080`.

## Project Structure

```text
.
├── .github/workflows/deploy.yml  # Build, push, and deploy pipeline
├── k8s/
│   ├── deployment.yaml           # EKS Deployment
│   └── service.yaml              # Kubernetes LoadBalancer Service
├── Dockerfile                    # Multi-stage, distroless container image
├── main.go                       # Go HTTP API
├── go.mod                        # Go module definition
├── providers.tf                  # AWS provider configuration
├── vpc.tf                        # VPC and subnet configuration
├── eks.tf                        # EKS cluster and managed node group
├── backend.tf                    # Remote Terraform state configuration
├── trust-policy.json             # Example GitHub Actions OIDC role trust policy
├── playbook.yml                  # Ansible Nginx gateway playbook
├── vars.yml                      # Vault setup guidance
└── README.md
```

## Prerequisites

Install and configure the following tools:

- Go 1.22 or later
- Docker
- Terraform 1.x
- AWS CLI v2
- `kubectl`
- Ansible (for gateway configuration)
- An AWS account with permissions for VPC, EKS, EC2, IAM, ECR, S3, and NAT Gateway resources
- An S3 bucket for Terraform state

Configure AWS credentials locally:

```powershell
aws configure
aws sts get-caller-identity
```

## Local Development

Run the API directly:

```powershell
go run .
```

The API will be available at `http://localhost:8080`.

Test the endpoints:

```powershell
curl http://localhost:8080/
curl http://localhost:8080/payment
curl http://localhost:8080/healthz
curl http://localhost:8080/ready
```

Format and test the Go module:

```powershell
gofmt -w main.go
go test ./...
go vet ./...
```

## Run with Docker

Build and run the production image:

```powershell
docker build -t payment-api:local .
docker run --rm -p 8080:8080 payment-api:local
```

The image uses the distroless `static-debian12` runtime and executes as the `nonroot` user.

## Provision AWS Infrastructure

Before running Terraform, update [backend.tf](backend.tf) if you do not use the existing S3 backend, and verify that the bucket already exists.

Initialize and review the plan:

```powershell
terraform init
terraform validate
terraform plan
```

Create the VPC and EKS cluster:

```powershell
terraform apply
```

Terraform creates:

- A VPC and internet gateway
- One NAT gateway
- Two public subnets
- Two private subnets
- An EKS cluster
- A managed node group with 1 to 3 nodes

Cluster provisioning can take 15–25 minutes.

Configure local `kubectl` access:

```powershell
aws eks update-kubeconfig --name payment-api-cluster --region us-east-1
kubectl get nodes
```

> Do not commit Terraform state or credentials. This repository excludes `*.tfstate`, `.terraform/`, `.tfvars`, `.env`, vault files, private keys, and kubeconfig files.

## Create the Amazon ECR Repository

The GitHub Actions workflow expects a repository named `payment-api` in `us-east-1`:

```powershell
aws ecr create-repository `
  --repository-name payment-api `
  --region us-east-1
```

Authenticate and push manually if needed:

```powershell
$ACCOUNT_ID = aws sts get-caller-identity --query Account --output text
$REGISTRY = "$ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com"

aws ecr get-login-password --region us-east-1 |
  docker login --username AWS --password-stdin $REGISTRY

docker build -t $REGISTRY/payment-api:local .
docker push $REGISTRY/payment-api:local
```

## Deploy to Kubernetes

The Deployment uses:

- 3 replicas
- Rolling update strategy with zero unavailable pods
- `100m` CPU and `128Mi` memory requests
- `250m` CPU and `256Mi` memory limits
- `/healthz` liveness probe
- `/ready` readiness probe

Apply the manifests:

```powershell
kubectl apply -f k8s/
kubectl rollout status deployment/payment-api -n kube-system
kubectl get pods,service -n kube-system
```

Retrieve the external Service address:

```powershell
kubectl get service payment-api-service -n kube-system
```

The Service exposes port `80` and forwards traffic to container port `8080`.

Update the image in [k8s/deployment.yaml](k8s/deployment.yaml) before applying a specific ECR image manually:

```powershell
kubectl set image deployment/payment-api `
  payment-api=<account>.dkr.ecr.us-east-1.amazonaws.com/payment-api:<tag> `
  -n kube-system
```

## GitHub Actions Deployment

The pipeline runs on pushes to `main` and performs these actions:

1. Checks out the repository.
2. Assumes an AWS IAM role using GitHub OIDC.
3. Logs in to Amazon ECR.
4. Builds and pushes an image tagged with the GitHub commit SHA.
5. Updates the local kubeconfig for `payment-api-cluster`.
6. Replaces the Deployment image and applies `k8s/`.
7. Waits for the rollout to complete.

Before enabling the workflow:

- Replace the role ARN in [.github/workflows/deploy.yml](.github/workflows/deploy.yml) with your IAM role ARN.
- Replace the AWS account ID and repository information as needed.
- Create an IAM role with a trust policy for GitHub Actions.
- Grant the role permissions for ECR push actions and `eks:DescribeCluster`, plus access required to read and update Kubernetes resources.
- Ensure the OIDC subject condition in [trust-policy.json](trust-policy.json) matches your GitHub owner, repository, and expected workflow/ref.
- Create the ECR repository before the first workflow run.

Example repository secret or variable names are intentionally not used in the current workflow. The AWS role ARN is currently repository-specific and must be reviewed before reuse.

## Ansible Gateway Configuration

[playbook.yml](playbook.yml) is designed to configure Nginx on hosts in the `gateway_servers` inventory group. It:

- Installs Nginx with `apt`
- Installs `templates/nginx.conf.j2` as `/etc/nginx/sites-available/default`
- Starts and enables Nginx
- Reloads Nginx when the template changes

Before running it, add:

1. An Ansible inventory containing `gateway_servers`.
2. [templates/nginx.conf.j2](templates/nginx.conf.j2), configured to proxy to the payment API endpoint.
3. Any vault variables and an Ansible Vault password workflow.

Because [vars.yml](vars.yml) only contains setup instructions and the Nginx template/inventory are absent, the playbook is currently an intended gateway setup rather than an immediately runnable one.

Run it after completing those files:

```powershell
ansible-playbook -i inventory/hosts.ini playbook.yml `
  --ask-vault-pass
```

## Security Notes

- Worker nodes run in private subnets.
- The cluster endpoint is publicly reachable in the current Terraform configuration; consider private endpoint access and a controlled administration network for production.
- Terraform state is encrypted in S3 and uses S3 native locking.
- No application database, secret store, TLS certificate, or authentication layer is implemented in the current API.
- The GitHub Actions workflow should use a dedicated least-privilege IAM role.
- Ansible Vault must hold real credentials if secrets are added; never commit `vault.yml`, private keys, or password files.
- Container images should be scanned and pinned to a reviewed digest for production deployments.

## Troubleshooting

Check Kubernetes resources:

```powershell
kubectl get all -n kube-system
kubectl describe deployment payment-api -n kube-system
kubectl describe pod <pod-name> -n kube-system
kubectl logs deployment/payment-api -n kube-system
kubectl get events -n kube-system --sort-by=.metadata.creationTimestamp
```

Check AWS and Terraform:

```powershell
terraform state list
aws eks describe-cluster --name payment-api-cluster --region us-east-1
aws ecr describe-repositories --region us-east-1
```

Common issues:

- **Pods use an old or inaccessible image:** verify the ECR URI and image tag in the Deployment.
- **Nodes are unavailable:** confirm the private subnet NAT and route tables allow node bootstrapping.
- **GitHub Actions cannot assume IAM:** verify the OIDC provider, trust policy subject, audience, account ID, and role ARN.
- **Service has no external address:** verify AWS Load Balancer permissions and wait for provisioning; inspect Service events.
- **Ansible reports missing template:** create `templates/nginx.conf.j2` and the inventory before executing the playbook.

## Cleanup

Delete Kubernetes resources first if they create AWS infrastructure:

```powershell
kubectl delete -f k8s/
```

Destroy Terraform resources:

```powershell
terraform destroy
```
