# Relay AWS Infrastructure

This baseline deploys the production topology with Terraform:

- ECS Fargate services for the Go backend and Next.js frontend;
- an internet-facing ALB with API/WebSocket path routing;
- private subnets behind one NAT gateway;
- encrypted PostgreSQL RDS and encrypted ElastiCache Redis;
- ECR repositories with scan-on-push enabled;
- CloudWatch log groups and ECS task roles;
- ECS CPU autoscaling, ALB alarms and an AWS-managed WAF rule set;
- Secrets Manager for the JWT secret.

## Deploy

```powershell
terraform init
Copy-Item terraform.tfvars.example terraform.tfvars
# Edit terraform.tfvars and provide real secrets and the ACM certificate ARN.
terraform fmt -recursive
terraform validate
terraform plan
terraform apply
```

Build and push images to the ECR URLs returned by `terraform output` before
re-running `terraform apply` with the desired immutable `image_tag`.

This is an intentionally small baseline. Before a high-availability launch,
add Route 53, NAT redundancy and a remote encrypted Terraform state backend.
