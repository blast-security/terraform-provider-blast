# Blast AWS collector (Terraform)

Deploys the read-only IAM roles Blast needs in your AWS Organization: the Terraform alternative to the CloudFormation stack in the [AWS Connector guide](https://docs.blast.security/first-steps/connecting-cloud-accounts).

```bash
git clone https://github.com/blast-security/terraform-provider-blast.git
cd terraform-provider-blast/modules/aws-collector
cp terraform.tfvars.example terraform.tfvars   # fill in your values
terraform init && terraform apply
```

Run it from the AWS Organizations management account. Full steps, including the bucket policy and connecting in Blast: [DEPLOY.md](DEPLOY.md).

This module uses only the AWS provider. It does not need the Blast provider or Blast API keys.
