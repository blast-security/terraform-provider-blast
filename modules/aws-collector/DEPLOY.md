# Blast Security — Terraform Deployment Guide

This Terraform module deploys the same AWS resources as `blast-role-cf.yaml` and handles the two supported scenarios automatically:

| Scenario | What gets created |
|---|---|
| Log-archive account ≠ Management account | `BlastUnitCollectorRole` in management account + StackSet deploying `BlastLogCollectorRole` to the log-archive account |
| Log-archive account = Management account | One `BlastLogCollectorRole` in the management account (BasePermissions + S3Access) |

---

## Prerequisites

- AWS Organizations with trusted access enabled for CloudFormation StackSets
- You must run Terraform **from the management account** (the account that owns AWS Organizations)
- Terraform ≥ 1.5.0
- AWS CLI configured for the management account

---

## Step 1 — Install Terraform

### macOS (Homebrew)
```bash
brew tap hashicorp/tap
brew install hashicorp/tap/terraform
terraform version
```

### Linux (official binary)
```bash
TERRAFORM_VERSION="1.9.5"
curl -fsSL "https://releases.hashicorp.com/terraform/${TERRAFORM_VERSION}/terraform_${TERRAFORM_VERSION}_linux_amd64.zip" -o /tmp/terraform.zip
unzip /tmp/terraform.zip -d /tmp
sudo mv /tmp/terraform /usr/local/bin/
terraform version
```

### Windows (winget)
```powershell
winget install HashiCorp.Terraform
terraform version
```

---

## Step 2 — Configure AWS credentials

Terraform uses the same credential chain as the AWS CLI.

### Option A — AWS SSO (recommended for org management)
```bash
aws configure sso
aws sso login --profile <your-profile>
export AWS_PROFILE=<your-profile>
```

### Option B — Access keys
```bash
export AWS_ACCESS_KEY_ID=AKIA...
export AWS_SECRET_ACCESS_KEY=...
export AWS_DEFAULT_REGION=us-east-1
```

Verify you're in the management account:
```bash
aws sts get-caller-identity
```

---

## Step 3 — Enable trusted access for StackSets (one-time)

If you haven't already enabled SERVICE_MANAGED StackSets for your org:

```bash
aws organizations enable-aws-service-principal \
  --service-principal stacksets.cloudformation.amazonaws.com
```

---

## Step 4 — Prepare your variables

```bash
cp terraform.tfvars.example terraform.tfvars
```

Edit `terraform.tfvars` with your values:

```hcl
external_id            = "YOUR_BLAST_EXTERNAL_ID"      # from Blast onboarding
log_archive_account_id = "123456789012"                # the account holding the CloudTrail bucket
bucket_arn             = "arn:aws:s3:::your-cloudtrail-bucket"
organizational_unit_id = "r-xxxx"                      # root or OU to deploy into
kms_key_arn            = ""                            # leave empty if bucket is not KMS-encrypted
deployment_region      = "us-east-1"                   # region to deploy the StackSet
```

Finding your organizational unit ID:
```bash
# Root ID
aws organizations list-roots --query 'Roots[0].Id' --output text

# Or list OUs under the root
aws organizations list-organizational-units-for-parent \
  --parent-id $(aws organizations list-roots --query 'Roots[0].Id' --output text)
```

---

## Step 5 — Deploy

```bash
# Initialize (downloads providers)
terraform init

# Preview what will be created
terraform plan

# Apply
terraform apply
```

Type `yes` when prompted. Terraform will display the created role ARNs in outputs.

---

## Step 6 — Share role ARNs with Blast

After `terraform apply` completes, copy the output values and provide them to Blast:

```
blast_management_unit_collector_role_arn = "arn:aws:iam::111122223333:role/BlastUnitCollectorRole"
blast_collector_stack_set_id             = "BlastCollectorStackSet:..."
```

If log-archive = management account, you'll see:
```
blast_management_log_collector_role_arn  = "arn:aws:iam::111122223333:role/BlastLogCollectorRole"
```

---

## Updating

To apply changes (e.g., adding a new OU):
```bash
terraform plan   # review changes
terraform apply
```

## Destroying

```bash
terraform destroy
```

> **Note:** StackSet instances must be removed before the StackSet itself. Terraform handles this order automatically.

---

## File layout

```
blast-terraform/
├── main.tf                   # Provider and account identity
├── variables.tf              # Input variables
├── locals.tf                 # Computed locals (conditions)
├── iam.tf                    # IAM roles and policies
├── stackset.tf               # CloudFormation StackSet + instance
├── stackset-template.yaml    # Inner CF template for member accounts
├── outputs.tf                # Output values
└── terraform.tfvars.example  # Example values (copy to terraform.tfvars)
```
