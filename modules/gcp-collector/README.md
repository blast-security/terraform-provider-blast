# Blast Security — GCP collector (Terraform)

Terraform equivalent of `onboard.sh`. It connects **one** GCP organization to Blast's collector using keyless **Workload Identity Federation**. No service account keys are created or shared.

| `onboard.sh` | This module |
| --- | --- |
| `--org-id` | `org_id` |
| `--host-project` | `host_project` |
| `--pubsub-topic` | `pubsub_topic` |
| `--log-bucket` | `log_bucket` |
| _(manual topic + sink steps in the docs)_ | `create_audit_log_pipeline = true` |
| `--name-prefix` | `name_prefix` |
| `--skip-apis` | `enable_apis = false` |
| `--blast-aws-account-id` / `--blast-aws-role-name` | `blast_aws_account_id` / `blast_aws_role_name` |
| `--dry-run` | `terraform plan` |
| `--destroy` | `terraform destroy` |

## What it creates

In the host project:

- A Workload Identity Pool (`<prefix>-pool`) and an AWS provider (`<prefix>-aws`). The provider trusts **exactly one** Blast AWS role ARN through an attribute condition.
- A read-only service account (`<prefix>-collector`) that the federated role impersonates (`roles/iam.workloadIdentityUser` on the principal set).
- `roles/serviceusage.serviceUsageConsumer` on the host project, granted to the SA and to the federated principal set.
- Enablement of the required APIs. They are never disabled on destroy.

On the organization, these read-only roles are granted to the SA:

| Role | Purpose |
| --- | --- |
| `roles/cloudasset.viewer` | Cloud Asset Inventory, IAM allow policies |
| `roles/browser` | Org / folder / project hierarchy |
| `roles/orgpolicy.policyViewer` | Org policies and custom constraints |
| `roles/accesscontextmanager.viewer` | VPC Service Controls |
| `roles/iam.viewer` | Deny policies, Principal Access Boundary, WIF pools |
| `roles/iam.organizationRoleViewer` | Custom role definitions |
| `roles/resourcemanager.tagViewer` | Tags used in IAM / deny / org-policy conditions |

Optional, choose one audit-log path:

- `create_audit_log_pipeline = true`: the module creates a topic in the host project (`<prefix>-audit-logs-topic`), an org-level log sink (`<prefix>-audit-logs-sink`, all children, filter `logName:"cloudaudit.googleapis.com"`) and the sink's publisher grant on the topic. It then subscribes Blast to it as below. Needs **Logs Configuration Writer** (`roles/logging.configWriter`) on the org.
- `pubsub_topic`: use your existing topic instead. Blast gets a **dedicated** pull subscription (`<prefix>-audit-logs`, 7-day retention, never expires) in the topic's project, plus `roles/pubsub.subscriber` on that subscription only.
- `log_bucket`: `roles/storage.objectViewer` on that bucket only.

All IAM uses additive `*_iam_member` resources. The module never overwrites existing org, project, bucket or subscription policies.

## Required permissions

Same as the script: Organization Administrator on the org; Owner on the host project (or Service Usage Admin, Workload Identity Pool Admin, Service Account Admin and Project IAM Admin); and Pub/Sub Admin on the topic's project.

## Usage

```hcl
provider "google" {
  user_project_override = true
  billing_project       = "acme-logging"
}

module "blast_gcp_collector" {
  source = "github.com/blast-security/terraform-provider-blast//modules/gcp-collector?ref=<tag>"

  org_id       = "123456789012"
  host_project = "acme-logging"
  pubsub_topic = "projects/acme-logging/topics/acme-audit-logs"
  # log_bucket = "acme-audit-logs-bucket"
}

output "blast_connection" {
  value = module.blast_gcp_collector.blast_connection
}
```

```bash
gcloud auth application-default login
terraform init
terraform plan        # preview, like --dry-run
terraform apply
terraform output -json blast_connection
```

Paste the values into the **Add GCP Integration** drawer in Blast. The subscription starts holding audit logs (7-day backlog) as soon as it exists, so finish the integration soon after `apply`.

## Outputs

| Output | Blast field |
| --- | --- |
| `gcp_org_id` | GCP Organization ID |
| `workload_identity_pool_provider_name` | Workload Identity Pool Provider |
| `service_account_email` | Service Account Email |
| `audience` | Audience |
| `pubsub_subscription_id` | Pub/Sub Subscription ID |
| `log_sink_bucket_name` | Log bucket (optional) |
| `blast_connection` | All of the above in one map |

## Offboarding

`terraform destroy` deletes the provider, pool, SA and subscription, and removes every grant. That revokes Blast's access.

> Deleted WIF pools and providers are **soft-deleted for 30 days** and block reuse of their IDs. To re-onboard within that window, either undelete them (`gcloud iam workload-identity-pools undelete <prefix>-pool --location=global --project=<host>`) or use a different `name_prefix`.

## Moving from `onboard.sh` to Terraform

If the org was already onboarded with the script, `apply` fails with `409 already exists` on the pool, provider, SA and subscription. Import them first (Terraform 1.5+):

```hcl
import {
  to = module.blast_gcp_collector.google_iam_workload_identity_pool.blast
  id = "projects/<host>/locations/global/workloadIdentityPools/blast-security-pool"
}
import {
  to = module.blast_gcp_collector.google_iam_workload_identity_pool_provider.aws
  id = "projects/<host>/locations/global/workloadIdentityPools/blast-security-pool/providers/blast-security-aws"
}
import {
  to = module.blast_gcp_collector.google_service_account.collector
  id = "projects/<host>/serviceAccounts/blast-security-collector@<host>.iam.gserviceaccount.com"
}
import {
  to = module.blast_gcp_collector.google_pubsub_subscription.audit_logs[0]
  id = "projects/<topic-project>/subscriptions/blast-security-audit-logs"
}
```

The IAM member grants don't need importing: re-adding an existing binding is a no-op.
