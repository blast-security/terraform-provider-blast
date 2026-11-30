output "blast_management_unit_collector_role_arn" {
  description = "ARN of BlastUnitCollectorRole (only when log-archive ≠ management account)"
  value       = local.log_archive_is_management_account ? null : aws_iam_role.blast_unit_collector[0].arn
}

output "blast_management_log_collector_role_arn" {
  description = "ARN of BlastLogCollectorRole in management account (only when log-archive = management account)"
  value       = local.log_archive_is_management_account ? aws_iam_role.blast_log_collector_in_mgmt[0].arn : null
}

output "blast_collector_stack_set_id" {
  description = "ID of the BlastCollectorStackSet (only when log-archive ≠ management account)"
  value       = local.log_archive_is_management_account ? null : aws_cloudformation_stack_set.blast_collector[0].id
}

data "aws_partition" "current" {}

output "blast_log_collector_role_arn" {
  description = "ARN of BlastLogCollectorRole in the log-archive account. Paste it into Blast as the Log Collector Role ARN"
  value       = "arn:${data.aws_partition.current.partition}:iam::${var.log_archive_account_id}:role/${var.blast_log_collector_role_name}"
}
