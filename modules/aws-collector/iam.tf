# ── Shared trust policy ────────────────────────────────────────────────────────
data "aws_iam_policy_document" "blast_trust" {
  statement {
    effect  = "Allow"
    actions = ["sts:AssumeRole"]
    principals {
      type        = "AWS"
      identifiers = [local.blast_trust_principal]
    }
    condition {
      test     = "StringEquals"
      variable = "sts:ExternalId"
      values   = [var.external_id]
    }
  }
  statement {
    effect  = "Allow"
    actions = ["sts:TagSession"]
    principals {
      type        = "AWS"
      identifiers = [local.blast_trust_principal]
    }
  }
}

# ── Base permissions (all metadata Sids, identical for both roles) ─────────────
data "aws_iam_policy_document" "base_permissions" {
  statement {
    sid    = "organizationsPermissions"
    effect = "Allow"
    actions = [
      "organizations:ListRoots",
      "organizations:DescribeOrganization",
      "organizations:ListAccountsForParent",
      "organizations:ListOrganizationalUnitsForParent",
      "organizations:DescribePolicy",
      "organizations:ListTargetsForPolicy",
      "organizations:ListPolicies",
      "organizations:ListParents",
      "organizations:DescribeEffectivePolicy",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "ec2Permissions"
    effect = "Allow"
    actions = [
      "ec2:DescribeInstances",
      "ec2:GetImageBlockPublicAccessState",
      "ec2:GetEbsEncryptionByDefault",
      "ec2:GetSnapshotBlockPublicAccessState",
      "ec2:DescribeRegions",
      "ec2:GetEbsDefaultKmsKeyId",
      "ec2:DescribeTags",
      "ec2:DescribeLaunchTemplates",
      "autoscaling:DescribeTags",
      "autoscaling:DescribeLaunchConfigurations",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "iamPermissions"
    effect = "Allow"
    actions = [
      "iam:GetRole",
      "iam:GetAccountPasswordPolicy",
      "iam:ListGroupPolicies",
      "iam:GetAccessKeyLastUsed",
      "iam:ListUserPolicies",
      "iam:ListMFADevices",
      "iam:GetUserPolicy",
      "iam:ListGroupsForUser",
      "iam:ListAttachedRolePolicies",
      "iam:ListAttachedUserPolicies",
      "iam:ListAttachedGroupPolicies",
      "iam:GetGroupPolicy",
      "iam:GetUser",
      "iam:ListRolePolicies",
      "iam:GetRolePolicy",
      "iam:ListAccessKeys",
      "iam:ListUsers",
      "iam:ListRoles",
      "iam:ListGroups",
      "iam:GetGroup",
      "iam:GetPolicy",
      "iam:GetPolicyVersion",
      "iam:ListMFADeviceTags",
      "iam:ListVirtualMFADevices",
      "iam:GetMFADevice",
      "iam:ListRoleTags",
      "iam:ListPolicyTags",
      "iam:ListUserTags",
      "iam:GetServiceLastAccessedDetailsWithEntities",
      "iam:GetServiceLastAccessedDetails",
      "iam:GenerateServiceLastAccessedDetails",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "s3Permissions"
    effect = "Allow"
    actions = [
      "s3:GetBucketPublicAccessBlock",
      "s3:GetEncryptionConfiguration",
      "s3:GetBucketWebsite",
      "s3:GetBucketLogging",
      "s3:GetBucketVersioning",
      "s3:GetBucketAcl",
      "s3:GetBucketLocation",
      "s3:GetBucketPolicy",
      "s3:GetReplicationConfiguration",
      "s3:GetAccountPublicAccessBlock",
      "s3:ListAllMyBuckets",
      "s3:ListAccessPoints",
      "s3:ListMultiRegionAccessPoints",
      "s3:GetAccessPoint",
      "s3:DescribeMultiRegionAccessPointOperation",
      "s3:GetAccessPointPolicyStatus",
      "s3:GetAccessPointPolicy",
      "s3:GetMultiRegionAccessPointPolicy",
      "s3:GetMultiRegionAccessPoint",
      "s3:GetMultiRegionAccessPointPolicyStatus",
      "s3tables:ListTableBuckets",
      "s3tables:ListTables",
      "s3tables:ListTagsForResource",
      "s3tables:GetTableBucketEncryption",
      "s3tables:GetTableBucketPolicy",
      "s3tables:GetTableEncryption",
      "s3tables:GetTableMetadataLocation",
      "s3tables:GetTablePolicy",
      "s3express:ListAccessPointsForDirectoryBuckets",
      "s3express:ListAllMyDirectoryBuckets",
      "s3express:GetAccessPoint",
      "s3express:ListTagsForResource",
      "s3express:GetBucketPolicy",
      "s3express:GetEncryptionConfiguration",
      "s3express:GetAccessPointPolicy",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "vpcPermissions"
    effect = "Allow"
    actions = [
      "ec2:DescribeInternetGateways",
      "ec2:DescribeVpcs",
      "ec2:DescribeVpcPeeringConnections",
      "ec2:DescribeFlowLogs",
      "ec2:DescribeVpcEndpoints",
      "ec2:DescribeSubnets",
      "ec2:DescribeRouteTables",
      "ec2:DescribeSecurityGroups",
      "ec2:DescribeInstanceImageMetadata",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "route53Permissions"
    effect = "Allow"
    actions = [
      "route53:ListHostedZonesByVPC",
      "route53:ListHostedZones",
      "route53:ListResourceRecordSets",
      "route53:GetHostedZone",
      "route53:ListVPCAssociationAuthorizations",
      "route53:ListTagsForResource",
      "route53:ListTagsForResources",
      "route53globalresolver:GetHostedZoneAssociation",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "kmsPermissions"
    effect = "Allow"
    actions = [
      "kms:ListKeys",
      "kms:ListKeyPolicies",
      "kms:GetKeyRotationStatus",
      "kms:ListAliases",
      "kms:GetKeyPolicy",
      "kms:DescribeKey",
      "kms:ListResourceTags",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "rdsPermissions"
    effect = "Allow"
    actions = [
      "rds:DescribeDBSnapshots",
      "rds:DescribeExportTasks",
      "rds:DescribeDBInstances",
      "rds:DescribeDBClusters",
      "rds:DescribeDBSnapshotAttributes",
      "rds:DescribeDBClusterSnapshots",
      "rds:ListTagsForResource",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "ebsPermissions"
    effect = "Allow"
    actions = [
      "ec2:DescribeSnapshotAttribute",
      "ec2:GetEbsEncryptionByDefault",
      "ec2:DescribeVolumes",
      "ec2:GetEbsDefaultKmsKeyId",
      "ec2:DescribeSnapshots",
      "ec2:GetSnapshotBlockPublicAccessState",
      "ec2:DescribeLockedSnapshots",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "guarddutyPermissions"
    effect = "Allow"
    actions = [
      "guardduty:ListMalwareProtectionPlans",
      "guardduty:ListPublishingDestinations",
      "guardduty:DescribePublishingDestination",
      "guardduty:GetMalwareProtectionPlan",
      "guardduty:GetDetector",
      "guardduty:ListDetectors",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "ramPermissions"
    effect = "Allow"
    actions = [
      "ram:GetResourceShares",
      "ram:ListPrincipals",
      "ram:ListResources",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "ssoPermissions"
    effect = "Allow"
    actions = [
      "sso:ListInstances",
      "sso:ListAccountAssignments",
      "identitystore:ListUsers",
      "identitystore:ListGroups",
      "identitystore:ListGroupMemberships",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "cloudtrailPermissions"
    effect = "Allow"
    actions = [
      "cloudtrail:GetEventSelectors",
      "cloudtrail:DescribeTrails",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "secretsmanagerPermissions"
    effect = "Allow"
    actions = [
      "secretsmanager:DescribeSecret",
      "secretsmanager:GetResourcePolicy",
      "secretsmanager:ListSecrets",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "lambdaPermissions"
    effect = "Allow"
    actions = [
      "lambda:ListAliases",
      "lambda:ListFunctions",
      "lambda:ListFunctionUrlConfigs",
      "lambda:ListLayers",
      "lambda:ListLayerVersions",
      "lambda:ListVersionsByFunction",
      "lambda:GetAlias",
      "lambda:GetFunctionConfiguration",
      "lambda:GetFunctionUrlConfig",
      "lambda:GetLayerVersion",
      "lambda:GetLayerVersionPolicy",
      "lambda:GetPolicy",
      "lambda:ListTags",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "sqsPermissions"
    effect = "Allow"
    actions = [
      "sqs:GetQueueAttributes",
      "sqs:GetQueueUrl",
      "sqs:ListQueues",
      "sqs:ListQueueTags",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "snsPermissions"
    effect = "Allow"
    actions = [
      "sns:ListTopics",
      "sns:GetDataProtectionPolicy",
      "sns:GetTopicAttributes",
      "sns:ListTagsForResource",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "dynamodbPermissions"
    effect = "Allow"
    actions = [
      "dynamodb:ListTagsOfResource",
      "dynamodb:ListTables",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "elasticachePermissions"
    effect = "Allow"
    actions = [
      "elasticache:DescribeCacheClusters",
      "elasticache:DescribeServerlessCaches",
      "elasticache:DescribeServerlessCacheSnapshots",
      "elasticache:DescribeSnapshots",
      "elasticache:DescribeUsers",
      "elasticache:ListTagsForResource",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "ssmPermissions"
    effect = "Allow"
    actions = [
      "ssm:DescribeParameters",
      "ssm:ListAssociations",
      "ssm:ListAssociationVersions",
      "ssm:ListDocumentMetadataHistory",
      "ssm:ListDocuments",
      "ssm:ListDocumentVersions",
      "ssm:ListTagsForResource",
      "ssm:GetResourcePolicies",
      "ssm:ListInstanceAssociations",
      "ssm:DescribeAssociation",
      "ssm:DescribeAssociationExecutions",
      "ssm:DescribeAssociationExecutionTargets",
      "ssm:DescribeAutomationExecutions",
      "ssm:DescribeDocument",
      "ssm:DescribeDocumentParameters",
      "ssm:DescribeDocumentPermission",
      "ssm:DescribeEffectiveInstanceAssociations",
      "ssm:DescribeInstanceAssociationsStatus",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "accountPermissions"
    effect = "Allow"
    actions = [
      "account:GetRegionOptStatus",
      "account:ListRegions",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "bedrockPermissions"
    effect = "Allow"
    actions = [
      "bedrock:ListGuardrails",
      "bedrock:GetGuardrail",
      "bedrock:GetResourcePolicy",
      "bedrock:GetAgent",
      "bedrock:GetAgentActionGroup",
      "bedrock:GetAgentAlias",
      "bedrock:GetAgentCollaborator",
      "bedrock:GetAgentKnowledgeBase",
      "bedrock:GetAgentMemory",
      "bedrock:GetAgentVersion",
      "bedrock:ListEnforcedGuardrailsConfiguration",
    ]
    resources = ["*"]
  }
  statement {
    sid    = "eksPermissions"
    effect = "Allow"
    actions = [
      "eks:ListAccessEntries",
      "eks:DescribeAccessEntry",
      "eks:ListAssociatedAccessPolicies",
      "eks:ListPodIdentityAssociations",
      "eks:DescribeNodegroup",
      "eks:DescribeIdentityProviderConfig",
      "eks:AccessKubernetesApi",
      "eks:DescribeCluster",
      "eks:ListAccessPolicies",
      "eks:ListClusters",
      "eks:ListIdentityProviderConfigs",
      "eks:DescribePodIdentityAssociation",
    ]
    resources = ["*"]
  }
  statement {
    sid       = "eksAccessEntryPermissions"
    effect    = "Allow"
    actions   = ["eks:CreateAccessEntry"]
    resources = ["*"]
    condition {
      test     = "StringEquals"
      variable = "eks:principalArn"
      values   = ["$${aws:PrincipalArn}"]
    }
    condition {
      test     = "StringEquals"
      variable = "eks:accessEntryType"
      values   = ["STANDARD"]
    }
    condition {
      test     = "Null"
      variable = "eks:kubernetesGroups"
      values   = ["true"]
    }
    condition {
      test     = "Null"
      variable = "eks:username"
      values   = ["true"]
    }
  }
  statement {
    sid       = "eksAccessPolicyPermissions"
    effect    = "Allow"
    actions   = ["eks:AssociateAccessPolicy"]
    resources = ["*"]
    condition {
      test     = "StringEquals"
      variable = "eks:policyArn"
      values   = ["arn:aws:eks::aws:cluster-access-policy/AmazonEKSViewPolicy"]
    }
    condition {
      test     = "StringEquals"
      variable = "eks:principalArn"
      values   = ["$${aws:PrincipalArn}"]
    }
  }
  statement {
    sid    = "SignInManageConsoleAuthorization"
    effect = "Allow"
    actions = [
      "signin:GetConsoleAuthorizationConfiguration",
      "signin:PutConsoleAuthorizationConfiguration",
      "signin:DeleteConsoleAuthorizationConfiguration",
      "signin:GetResourcePolicy",
      "signin:ListResourcePermissionStatements",
      "signin:PutResourcePermissionStatement",
      "signin:DeleteResourcePermissionStatement",
    ]
    resources = ["*"]
  }
}

# ── S3 access policy (log collector) ──────────────────────────────────────────
data "aws_iam_policy_document" "s3_access" {
  statement {
    sid    = "s3ListPermissions"
    effect = "Allow"
    actions = [
      "s3:ListBucket",
      "s3:GetBucketLocation",
    ]
    resources = [var.bucket_arn]
  }
  statement {
    sid       = "s3ObjectAccess"
    effect    = "Allow"
    actions   = ["s3:GetObject"]
    resources = ["${var.bucket_arn}/*"]
  }
}

# ── KMS access policy (optional) ──────────────────────────────────────────────
data "aws_iam_policy_document" "kms_access" {
  count = local.has_kms_key ? 1 : 0

  statement {
    sid    = "KMSDecryptLogs"
    effect = "Allow"
    actions = [
      "kms:Decrypt",
      "kms:GenerateDataKey",
      "kms:DescribeKey",
    ]
    resources = [var.kms_key_arn]
  }
}

# ══════════════════════════════════════════════════════════════════════════════
# Case 1: Log-Archive ≠ Management account
#   → Create BlastUnitCollectorRole (metadata only)
#   → BlastLogCollectorRole is created in log-archive account via StackSet
# ══════════════════════════════════════════════════════════════════════════════

resource "aws_iam_role" "blast_unit_collector" {
  count = local.log_archive_is_management_account ? 0 : 1

  name               = var.blast_unit_collector_role_name
  assume_role_policy = data.aws_iam_policy_document.blast_trust.json
}

resource "aws_iam_role_policy" "blast_unit_collector_base" {
  count = local.log_archive_is_management_account ? 0 : 1

  name   = "${var.blast_unit_collector_role_name}-BasePermissions"
  role   = aws_iam_role.blast_unit_collector[0].id
  policy = data.aws_iam_policy_document.base_permissions.json
}

# ══════════════════════════════════════════════════════════════════════════════
# Case 2: Log-Archive = Management account
#   → Create BlastLogCollectorRole with BasePermissions + S3Access
#   → One role serves both metadata collection and log collection
# ══════════════════════════════════════════════════════════════════════════════

resource "aws_iam_role" "blast_log_collector_in_mgmt" {
  count = local.log_archive_is_management_account ? 1 : 0

  name               = var.blast_log_collector_role_name
  assume_role_policy = data.aws_iam_policy_document.blast_trust.json
}

resource "aws_iam_role_policy" "blast_log_collector_in_mgmt_base" {
  count = local.log_archive_is_management_account ? 1 : 0

  name   = "${var.blast_log_collector_role_name}-BasePermissions"
  role   = aws_iam_role.blast_log_collector_in_mgmt[0].id
  policy = data.aws_iam_policy_document.base_permissions.json
}

resource "aws_iam_role_policy" "blast_log_collector_in_mgmt_s3" {
  count = local.log_archive_is_management_account ? 1 : 0

  name   = "${var.blast_log_collector_role_name}-S3Access"
  role   = aws_iam_role.blast_log_collector_in_mgmt[0].id
  policy = data.aws_iam_policy_document.s3_access.json
}

resource "aws_iam_role_policy" "blast_log_collector_in_mgmt_kms" {
  count = (local.log_archive_is_management_account && local.has_kms_key) ? 1 : 0

  name   = "${var.blast_log_collector_role_name}-KMSAccess"
  role   = aws_iam_role.blast_log_collector_in_mgmt[0].id
  policy = data.aws_iam_policy_document.kms_access[0].json
}
