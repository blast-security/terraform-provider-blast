# ══════════════════════════════════════════════════════════════════════════════
# CloudFormation StackSet — deploys BlastLogCollectorRole to the log-archive
# account and BlastUnitCollectorRole to every other member account in the OU,
# excluding the management account.
# Only deployed when log-archive account ≠ management account.
# ══════════════════════════════════════════════════════════════════════════════

locals {
  # Render the inner CF template from the local file
  stackset_template = file("${path.module}/stackset-template.yaml")
}

resource "aws_cloudformation_stack_set" "blast_collector" {
  count = local.log_archive_is_management_account ? 0 : 1

  name             = "BlastCollectorStackSet"
  description      = "Deploys Blast collector roles to member accounts (BlastLogCollectorRole in log-archive)"
  permission_model = "SERVICE_MANAGED"
  template_body    = local.stackset_template

  auto_deployment {
    enabled                          = true
    retain_stacks_on_account_removal = false
  }

  capabilities = ["CAPABILITY_NAMED_IAM"]

  parameters = {
    ExternalId                 = var.external_id
    BlastUnitCollectorRoleName = var.blast_unit_collector_role_name
    BlastLogCollectorRoleName  = var.blast_log_collector_role_name
    LogArchiveAccountId        = var.log_archive_account_id
    BucketArn                  = var.bucket_arn
    KmsKeyArn                  = var.kms_key_arn
  }

  operation_preferences {
    failure_tolerance_percentage = 100
    max_concurrent_percentage    = 100
    region_concurrency_type      = "PARALLEL"
  }

  lifecycle {
    ignore_changes = [administration_role_arn]
  }
}

resource "aws_cloudformation_stack_set_instance" "blast_collector" {
  count = local.log_archive_is_management_account ? 0 : 1

  stack_set_name            = aws_cloudformation_stack_set.blast_collector[0].name
  stack_set_instance_region = var.deployment_region

  deployment_targets {
    organizational_unit_ids = [var.organizational_unit_id]
    # Exclude management account — SERVICE_MANAGED cannot deploy into it
    account_filter_type = "DIFFERENCE"
    accounts            = [data.aws_caller_identity.current.account_id]
  }

  operation_preferences {
    failure_tolerance_percentage = 100
    max_concurrent_percentage    = 100
    region_concurrency_type      = "PARALLEL"
  }
}
