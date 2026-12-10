###############################################################################
# The GCPOrgConnection values to paste into Blast's Add GCP Integration drawer
###############################################################################

output "gcp_org_id" {
  description = "Numeric GCP organization ID."
  value       = var.org_id
}

output "workload_identity_pool_provider_name" {
  description = "Full resource name of the AWS provider (projects/<number>/locations/global/workloadIdentityPools/<pool>/providers/<provider>)."
  value       = google_iam_workload_identity_pool_provider.aws.name
}

output "service_account_email" {
  description = "Email of the read-only collector service account."
  value       = google_service_account.collector.email
}

output "audience" {
  description = "STS audience for the federated token exchange."
  value       = "//iam.googleapis.com/${google_iam_workload_identity_pool_provider.aws.name}"
}

output "log_sink_bucket_name" {
  description = "Audit-log bucket Blast reads from (null if not configured)."
  value       = var.log_bucket
}

output "pubsub_subscription_id" {
  description = "Dedicated Pub/Sub subscription Blast pulls from (null if not configured)."
  value       = local.pubsub_enabled ? google_pubsub_subscription.audit_logs[0].id : null
}

output "blast_connection" {
  description = "All connection values in one object — same block onboard.sh prints."
  value = { for k, v in {
    gcp_org_id                           = var.org_id
    workload_identity_pool_provider_name = google_iam_workload_identity_pool_provider.aws.name
    service_account_email                = google_service_account.collector.email
    audience                             = "//iam.googleapis.com/${google_iam_workload_identity_pool_provider.aws.name}"
    log_sink_bucket_name                 = var.log_bucket
    pubsub_subscription_id               = local.pubsub_enabled ? google_pubsub_subscription.audit_logs[0].id : null
  } : k => v if v != null }
}

output "trusted_aws_role_arn" {
  description = "The single AWS role ARN the provider trusts (for review)."
  value       = local.role_arn
}

output "host_project_number" {
  description = "Host project number."
  value       = data.google_project.host.number
}

output "audit_log_topic" {
  description = "Topic Blast's subscription reads from (the one you passed in, or the one the module created)."
  value       = local.effective_topic
}

output "audit_log_sink_writer_identity" {
  description = "Writer identity of the org sink the module created (null if create_audit_log_pipeline = false)."
  value       = local.create_pipeline ? google_logging_organization_sink.audit_logs[0].writer_identity : null
}
