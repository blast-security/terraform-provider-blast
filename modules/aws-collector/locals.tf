locals {
  # True when the Log-Archive account is the same as the Management account
  log_archive_is_management_account = (
    data.aws_caller_identity.current.account_id == var.log_archive_account_id
  )

  # True when a KMS key ARN was provided
  has_kms_key = var.kms_key_arn != ""

  # Trust principal used by both roles
  blast_trust_principal = "arn:aws:iam::535002890306:role/blast-collector-role"
}
