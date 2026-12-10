###############################################################################
# Blast Security — GCP org onboarding (TERRAFORM method)
#
# Same result as onboard.sh: keyless Workload Identity Federation from Blast's
# AWS collector role to a read-only service account in your host project.
# No service-account keys are created. `terraform destroy` revokes access.
###############################################################################

locals {
  pool_id     = "${var.name_prefix}-pool"
  provider_id = "${var.name_prefix}-aws"
  sa_id       = "${var.name_prefix}-collector"

  # The exact — and only — AWS identity this org trusts. GetCallerIdentity on an
  # assumed role returns arn:aws:sts::<acct>:assumed-role/<role>/<session>; the
  # attribute mapping strips the session name so the condition pins the role.
  role_arn = "arn:aws:sts::${var.blast_aws_account_id}:assumed-role/${var.blast_aws_role_name}"

  create_pipeline = var.create_audit_log_pipeline
  topic_name      = coalesce(var.audit_log_topic_name, "${var.name_prefix}-audit-logs-topic")
  sink_name       = coalesce(var.audit_log_sink_name, "${var.name_prefix}-audit-logs-sink")

  # The topic Blast subscribes to: one you pass in, or the one this module creates.
  effective_topic = local.create_pipeline ? "projects/${var.host_project}/topics/${local.topic_name}" : var.pubsub_topic

  pubsub_enabled      = local.effective_topic != null
  pubsub_sub_project  = local.pubsub_enabled ? split("/", local.effective_topic)[1] : null
  pubsub_sub_name     = "${var.name_prefix}-audit-logs"
  log_bucket_enabled  = var.log_bucket != null

  apis = concat(
    [
      "iam.googleapis.com",
      "iamcredentials.googleapis.com",
      "sts.googleapis.com",
      "orgpolicy.googleapis.com",
      "accesscontextmanager.googleapis.com",
      "cloudasset.googleapis.com",
      "cloudresourcemanager.googleapis.com",
      "storage.googleapis.com",
    ],
    local.pubsub_enabled ? ["pubsub.googleapis.com"] : [],
    local.create_pipeline ? ["logging.googleapis.com"] : [],
  )

  # principalSet keyed on the same attribute.aws_role the provider condition pins.
  principal_set = "principalSet://iam.googleapis.com/${google_iam_workload_identity_pool.blast.name}/attribute.aws_role/${local.role_arn}"
}

data "google_project" "host" {
  project_id = var.host_project

  lifecycle {
    precondition {
      condition     = !(var.create_audit_log_pipeline && var.pubsub_topic != null)
      error_message = "Set either pubsub_topic (use your existing topic) or create_audit_log_pipeline = true (module creates one), not both."
    }
  }
}

# --- 1. Required APIs on the host project -------------------------------------
resource "google_project_service" "required" {
  for_each = var.enable_apis ? toset(local.apis) : toset([])

  project = var.host_project
  service = each.value

  # Same as the script's teardown: APIs may be used elsewhere, leave them on.
  disable_on_destroy         = false
  disable_dependent_services = false
}

# --- 2. Workload Identity Pool -------------------------------------------------
# NOTE: deleted pools/providers are SOFT-DELETED for 30 days and block reuse of
# the ID. To re-onboard after a destroy, undelete them or change name_prefix.
resource "google_iam_workload_identity_pool" "blast" {
  project                   = var.host_project
  workload_identity_pool_id = local.pool_id
  display_name              = "Blast Security"
  description               = "Federates Blast Security's AWS collector identity. Managed by Blast onboarding (Terraform)."

  depends_on = [google_project_service.required]
}

# --- 3. AWS provider (the security-critical trust boundary) -------------------
resource "google_iam_workload_identity_pool_provider" "aws" {
  project                            = var.host_project
  workload_identity_pool_id          = google_iam_workload_identity_pool.blast.workload_identity_pool_id
  workload_identity_pool_provider_id = local.provider_id
  display_name                       = "Blast AWS collector"
  description                        = "Trusts exactly one AWS IAM role: ${local.role_arn}"

  aws {
    account_id = var.blast_aws_account_id
  }

  # Google's documented default mapping for AWS: aws_role = role ARN with the
  # session name stripped. attribute.aws_role is what the condition pins — it
  # MUST be the exact role ARN, never just the account.
  attribute_mapping = {
    "google.subject"        = "assertion.arn"
    "attribute.aws_role"    = "assertion.arn.contains('assumed-role') ? assertion.arn.extract('{account_arn}assumed-role/') + 'assumed-role/' + assertion.arn.extract('assumed-role/{role_name}/') : assertion.arn"
    "attribute.aws_account" = "assertion.account"
  }

  attribute_condition = "attribute.aws_role == \"${local.role_arn}\""
}

# --- 4. Read-only collector Service Account -----------------------------------
resource "google_service_account" "collector" {
  project      = var.host_project
  account_id   = local.sa_id
  display_name = "Blast Security Collector"
  description  = "Read-only identity impersonated by Blast's federated AWS collector. Managed by Blast onboarding (Terraform)."

  depends_on = [google_project_service.required]
}

# --- 5. Org-level read grants (additive, *_iam_member — never authoritative) ---
resource "google_organization_iam_member" "collector_read" {
  for_each = toset(var.org_roles)

  org_id = var.org_id
  role   = each.value
  member = "serviceAccount:${google_service_account.collector.email}"
}

# --- 6. Impersonation binding (federated role -> SA) --------------------------
resource "google_service_account_iam_member" "wif_impersonation" {
  service_account_id = google_service_account.collector.name
  role               = "roles/iam.workloadIdentityUser"
  member             = local.principal_set
}

# --- 7. Quota-project consumer (SA + federated principalSet) ------------------
# Org-scoped Cloud Asset calls are quota'd against the host project. The SA grant
# covers ListAssets; the principalSet grant covers the generateAccessToken call,
# which runs as the raw federated principal BEFORE impersonation completes.
resource "google_project_iam_member" "quota_consumer_sa" {
  project = var.host_project
  role    = "roles/serviceusage.serviceUsageConsumer"
  member  = "serviceAccount:${google_service_account.collector.email}"
}

resource "google_project_iam_member" "quota_consumer_principal_set" {
  project = var.host_project
  role    = "roles/serviceusage.serviceUsageConsumer"
  member  = local.principal_set
}

# --- 8. Optional: audit-log bucket read ---------------------------------------
resource "google_storage_bucket_iam_member" "log_bucket_read" {
  count = local.log_bucket_enabled ? 1 : 0

  bucket = var.log_bucket
  role   = "roles/storage.objectViewer"
  member = "serviceAccount:${google_service_account.collector.email}"
}

# --- 9a. Optional: create the audit-log pipeline (topic + org sink) -----------
resource "google_pubsub_topic" "audit_logs" {
  count = local.create_pipeline ? 1 : 0

  project = var.host_project
  name    = local.topic_name

  depends_on = [google_project_service.required]
}

resource "google_logging_organization_sink" "audit_logs" {
  count = local.create_pipeline ? 1 : 0

  org_id           = var.org_id
  name             = local.sink_name
  destination      = "pubsub.googleapis.com/${google_pubsub_topic.audit_logs[0].id}"
  filter           = var.audit_log_filter
  include_children = true
}

# Let the sink's writer identity publish to the topic.
resource "google_pubsub_topic_iam_member" "sink_publisher" {
  count = local.create_pipeline ? 1 : 0

  project = var.host_project
  topic   = google_pubsub_topic.audit_logs[0].name
  role    = "roles/pubsub.publisher"
  member  = google_logging_organization_sink.audit_logs[0].writer_identity
}

# --- 9b. Optional: dedicated Pub/Sub pull subscription ------------------------
# You own the topic (fed by your audit-log sink). Pub/Sub splits delivery across
# a topic's subscriptions, so Blast gets its OWN subscription — sharing one would
# drop messages. Never expires; keeps a 7-day backlog.
resource "google_pubsub_subscription" "audit_logs" {
  count = local.pubsub_enabled ? 1 : 0

  project = local.pubsub_sub_project
  name    = local.pubsub_sub_name
  topic   = local.create_pipeline ? google_pubsub_topic.audit_logs[0].id : var.pubsub_topic

  message_retention_duration = "604800s" # 7d

  expiration_policy {
    ttl = "" # never expire
  }

  depends_on = [google_project_service.required]
}

resource "google_pubsub_subscription_iam_member" "collector_subscriber" {
  count = local.pubsub_enabled ? 1 : 0

  project      = local.pubsub_sub_project
  subscription = google_pubsub_subscription.audit_logs[0].name
  role         = "roles/pubsub.subscriber"
  member       = "serviceAccount:${google_service_account.collector.email}"
}
