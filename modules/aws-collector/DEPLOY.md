# Blast Security — Terraform Deployment Guide

This Terraform module is the Terraform alternative to the CloudFormation stack in the [AWS Connector guide](https://docs.blast.security/first-steps/connecting-cloud-accounts). It deploys the same AWS resources as `blast-role-cf.yaml` and handles the two supported scenarios automatically:

| Scenario | What gets created |
|---|---|
| Log-archive account ≠ Management account | `BlastUnitCollectorRole` in management account + StackSet deploying `BlastLogCollectorRole` to the log-archive account and `BlastUnitCollectorRole` to every other member account in the OU |
| Log-archive account = Management account | One `BlastLogCollectorRole` in the management account (BasePermissions + S3Access) |

---

## Prerequisites

- AWS Organizations with trusted access enabled for CloudFormation StackSets
- You must run Terraform **from the management account** (the account that owns AWS Organizations)
- Terraform ≥ 1.5.0
- AWS CLI configured for the management account

---

## Step 1 — Get the module

```bash
git clone https://github.com/blast-security/terraform-provider-blast.git
cd terraform-provider-blast/modules/aws-collector
```

Run every command below from `modules/aws-collector`. Later, `git pull` gets updates.

---

## Step 2 — Install Terraform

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

## Step 3 — Configure AWS credentials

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

## Step 4 — Enable trusted access for StackSets (one-time)

If you haven't already enabled SERVICE_MANAGED StackSets for your org:

```bash
aws organizations enable-aws-service-principal \
  --service-principal stacksets.cloudformation.amazonaws.com
```

---

## Step 5 — Prepare your variables

In `modules/aws-collector`:

```bash
cp terraform.tfvars.example terraform.tfvars
```

`terraform.tfvars` is git-ignored, so your values stay local.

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

## Step 6 — Deploy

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

## Step 7 — Add the bucket policy in the Log-Archive account

Terraform runs in the management account, so it can't edit the CloudTrail bucket in the Log-Archive account. S3 needs a bucket policy **and** the role's own permissions; without the bucket policy, log collection fails with `AccessDenied`.

After the apply, add this statement to the CloudTrail bucket policy (in the Log-Archive account):

```json
{
  "Sid": "BlastLogCollectorRead",
  "Effect": "Allow",
  "Principal": { "AWS": "<blast_log_collector_role_arn output>" },
  "Action": ["s3:ListBucket", "s3:GetBucketLocation", "s3:GetObject"],
  "Resource": ["arn:aws:s3:::<BUCKET_NAME>", "arn:aws:s3:::<BUCKET_NAME>/*"]
}
```

If the bucket is KMS-encrypted, also allow `kms:Decrypt` for the same role in the KMS key policy. `kms_key_arn` only adds the role-side permission.

---

## Step 8 — Connect in Blast

```bash
terraform output
```

In Blast, go to **Settings → Integrations → AWS → Add AWS Organization** and follow [Step 2 of the AWS Connector guide](https://docs.blast.security/first-steps/connecting-cloud-accounts#step-2-—-connect-in-blast). Paste:

| Blast field | Terraform output |
|---|---|
| Management account Role ARN | `blast_management_unit_collector_role_arn` (or `blast_management_log_collector_role_arn` when log-archive = management) |
| Log Collector Role ARN | `blast_log_collector_role_arn` |
| CloudTrail S3 Bucket ARN | your `bucket_arn` |

The optional write role for org-level security controls is not part of this module. Deploy it as described in [Step 4 of the AWS Connector guide](https://docs.blast.security/first-steps/connecting-cloud-accounts#step-4-—-enable-write-permissions-for-org-level-security-controls-optional).

---

## Updating

To apply changes (e.g., adding a new OU), from `modules/aws-collector`:
```bash
git pull         # get the latest module version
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
terraform-provider-blast/modules/aws-collector/
├── main.tf                   # Provider and account identity
├── variables.tf              # Input variables
├── locals.tf                 # Computed locals (conditions)
├── iam.tf                    # IAM roles and policies
├── stackset.tf               # CloudFormation StackSet + instance
├── stackset-template.yaml    # Inner CF template for member accounts
├── outputs.tf                # Output values
└── terraform.tfvars.example  # Example values (copy to terraform.tfvars)
```
