###############################################################################
# Required
###############################################################################

variable "org_id" {
  description = "NUMERIC GCP organization ID (not the domain). Find it with: gcloud organizations list"
  type        = string

  validation {
    condition     = can(regex("^[0-9]+$", var.org_id))
    error_message = "org_id must be the NUMERIC org ID, not the domain."
  }
}

variable "host_project" {
  description = "Project ID that holds Blast's resources (WIF pool/provider, service account) and is used as the quota project."
  type        = string
}

###############################################################################
# Audit-log paths (optional — omit both for inventory only)
###############################################################################

variable "pubsub_topic" {
  description = <<-EOT
    Full path of your EXISTING audit-log Pub/Sub topic: projects/<project>/topics/<name>.
    The module creates a DEDICATED pull subscription on it (in the topic's project,
    named <name_prefix>-audit-logs) and grants the collector subscriber on it.
    Null = no Pub/Sub log path.
  EOT
  type        = string
  default     = null

  validation {
    condition     = var.pubsub_topic == null || can(regex("^projects/[^/]+/topics/[^/]+$", var.pubsub_topic))
    error_message = "pubsub_topic must be a full path: projects/<project>/topics/<name>."
  }
}

variable "create_audit_log_pipeline" {
  description = <<-EOT
    Create the audit-log path for you: a Pub/Sub topic in the host project, an
    org-level log sink (all children) routing Cloud Audit Logs to it, and the
    sink's publisher grant. Mutually exclusive with pubsub_topic.
  EOT
  type        = bool
  default     = false
}

variable "audit_log_topic_name" {
  description = "Topic name used when create_audit_log_pipeline = true. Defaults to <name_prefix>-audit-logs-topic."
  type        = string
  default     = null
}

variable "audit_log_sink_name" {
  description = "Org-level sink name used when create_audit_log_pipeline = true. Defaults to <name_prefix>-audit-logs-sink."
  type        = string
  default     = null
}

variable "audit_log_filter" {
  description = "Log filter for the org sink. The default matches every audit log type (Admin Activity, System Event, Policy Denied, and Data Access when enabled)."
  type        = string
  default     = "logName:\"cloudaudit.googleapis.com\""
}

variable "log_bucket" {
  description = "Name (without gs://) of your EXISTING audit-log GCS bucket. Grants bucket-scoped roles/storage.objectViewer. Null = skip."
  type        = string
  default     = null
}

###############################################################################
# Naming / behaviour
###############################################################################

variable "name_prefix" {
  description = "Prefix for the pool (<prefix>-pool), provider (<prefix>-aws), service account (<prefix>-collector) and subscription (<prefix>-audit-logs)."
  type        = string
  default     = "blast-security"

  validation {
    # SA IDs are 6-30 chars and "-collector" adds 10, so the prefix is capped at 20.
    condition     = can(regex("^[a-z][a-z0-9-]{2,19}$", var.name_prefix))
    error_message = "name_prefix must be 3-20 chars, start with a lowercase letter, and contain only lowercase letters, digits and hyphens."
  }
}

variable "enable_apis" {
  description = "Enable the required Google APIs on the host project. Set false if they are already enabled (equivalent to --skip-apis). APIs are never disabled on destroy."
  type        = bool
  default     = true
}

###############################################################################
# Blast collector identity — do not change unless Blast instructs you to
###############################################################################

variable "blast_aws_account_id" {
  description = "Blast's AWS account ID that hosts the collector. Do not change unless Blast instructs you to."
  type        = string
  default     = "535002890306"

  validation {
    condition     = can(regex("^[0-9]{12}$", var.blast_aws_account_id))
    error_message = "blast_aws_account_id must be a 12-digit AWS account ID."
  }
}

variable "blast_aws_role_name" {
  description = "Name of Blast's AWS collector IAM role. The provider trusts EXACTLY this role. Do not change unless Blast instructs you to."
  type        = string
  default     = "blast-gcp-collector-role"
}

variable "org_roles" {
  description = "Org-level read-only roles granted to the collector service account. Defaults match onboard.sh; only change if Blast instructs you to."
  type        = list(string)
  default = [
    "roles/cloudasset.viewer",                # Cloud Asset Inventory: assets, IAM allow policies, analyzeIamPolicy
    "roles/browser",                          # org/folder/project hierarchy
    "roles/orgpolicy.policyViewer",           # org policies + custom constraints
    "roles/accesscontextmanager.viewer",      # VPC-SC: access policies/levels, perimeters, user access bindings
    "roles/iam.viewer",                       # deny policies, Principal Access Boundary, workforce/workload pools
    "roles/iam.organizationRoleViewer",       # org + project custom role definitions
    "roles/resourcemanager.tagViewer",        # tags referenced by IAM/deny/org-policy conditions
  ]
}
