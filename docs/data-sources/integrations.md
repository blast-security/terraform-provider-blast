---
page_title: "blast_integrations Data Source"
subcategory: ""
description: |-
  List Blast integrations, optionally filtered by type.
---

# blast_integrations (Data Source)

Lists all Blast integrations for the tenant, optionally filtered by type. Returns one entry per connected integration (Slack, Jira, GitHub, etc.).

Integrations are tenant-wide; `project_id` is accepted but has no effect on what is returned.

## Example Usage

```terraform
data "blast_integrations" "all" {}

data "blast_integrations" "slack_only" {
  type = "SLACK"
}

output "total_integrations" {
  value = length(data.blast_integrations.all.integrations)
}
```

## Argument Reference

* `project_id` (Optional) — Blast project ID. Overrides the provider default. Integrations are tenant-wide; this field is accepted but ignored by the API.
* `type` (Optional) — Filter by integration type: `SLACK`, `TEAMS`, `JIRA`, `GITHUB`, `GITLAB`, `BITBUCKET`, or `WEBHOOK`.

## Attribute Reference

* `integrations` — List of integrations matching the filter. Each element contains:
  * `id` — Integration ID.
  * `type` — Integration type.
  * `name` — Internal name.
  * `display_name` — Product display name.
  * `status` — `ACTIVE`, `INACTIVE`, or `DISABLED`.
  * `connected` — `true` when `status` is `ACTIVE`.
  * `last_tested_at` — Timestamp of the last connection check. `null` if never checked.
  * `last_error_message` — Last failure reason. `null` when no error.
  * `last_error_at` — Timestamp of the last failure. `null` when no error.
  * `last_edited_at` — Timestamp of the last configuration change. `null` if never edited.
