variable "external_id" {
  type        = string
  description = "ExternalId provided by Blast Security to secure AssumeRole calls"
}

variable "blast_unit_collector_role_name" {
  type        = string
  default     = "BlastUnitCollectorRole"
  description = "IAM Role name for the Blast Unit Collector"
}

variable "blast_log_collector_role_name" {
  type        = string
  default     = "BlastLogCollectorRole"
  description = "IAM Role name for the Blast Log Collector"
}

variable "log_archive_account_id" {
  type        = string
  description = "12-digit AWS Account ID of the Log-Archive account"
  validation {
    condition     = can(regex("^[0-9]{12}$", var.log_archive_account_id))
    error_message = "Must be a 12-digit AWS account ID."
  }
}

variable "bucket_arn" {
  type        = string
  description = "ARN of the CloudTrail S3 bucket (e.g. arn:aws:s3:::my-cloudtrail-bucket)"
  validation {
    condition     = can(regex("^arn:aws[a-zA-Z-]*:s3:::", var.bucket_arn))
    error_message = "Must be a valid S3 bucket ARN."
  }
}

variable "kms_key_arn" {
  type        = string
  default     = ""
  description = "ARN of the KMS key used to encrypt CloudTrail logs (optional)"
}

variable "organizational_unit_id" {
  type        = string
  description = "Root ID (r-xxxx) or OU ID (ou-xxxx-xxxxxxxx) to deploy the StackSet into"
  validation {
    condition     = can(regex("^(r-[0-9a-z]{4,32}|ou-[0-9a-z]{4,32}-[a-z0-9]{8,32})$", var.organizational_unit_id))
    error_message = "Must be an org root ID (r-xxxx) or OU ID (ou-xxxx-xxxxxxxx)."
  }
}

variable "deployment_region" {
  type        = string
  default     = "us-east-1"
  description = "AWS region where StackSet instances will be deployed"
}
