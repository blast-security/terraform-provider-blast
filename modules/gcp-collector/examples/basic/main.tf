# Run as an Organization Admin with the host-project roles listed in the module README:
#   gcloud auth application-default login
#   terraform init && terraform plan    # plan == the script's --dry-run
#   terraform apply
#   terraform output -json blast_connection   # paste into Blast

provider "google" {
  # Org-scoped calls need a quota project; use the host project.
  user_project_override = true
  billing_project       = var.host_project
}

variable "org_id" { type = string }
variable "host_project" { type = string }
variable "pubsub_topic" {
  type    = string
  default = null
}
variable "create_audit_log_pipeline" {
  type    = bool
  default = false
}
variable "log_bucket" {
  type    = string
  default = null
}

module "blast_gcp_collector" {
  source = "../.."
  # From the repo: source = "github.com/blast-security/terraform-provider-blast//modules/gcp-collector?ref=<tag>"

  org_id       = var.org_id
  host_project = var.host_project
  pubsub_topic = var.pubsub_topic # e.g. "projects/acme-logging/topics/acme-audit-logs"
  log_bucket   = var.log_bucket   # optional

  # No audit-log topic yet? Leave pubsub_topic null and let the module create
  # the topic + org-level sink instead:
  create_audit_log_pipeline = var.create_audit_log_pipeline
}

output "blast_connection" {
  value = module.blast_gcp_collector.blast_connection
}
