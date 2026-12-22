---
page_title: "blast_integration Data Source"
subcategory: ""
description: |-
  Look up a single Blast integration by ID.
---

# blast_integration (Data Source)

Look up a single Blast integration by ID. Use this to read the status and metadata of a connected integration (Slack, Jira, GitHub, etc.).

Integrations are tenant-wide; `project_id` is accepted but has no effect on what is returned.

## Example Usage

```terraform
data "blast_integration" "slack" {
  id = "<INTEGRATION_ID>"
}

output "slack_status" {
  value = data.blast_integration.slack.status
}
```

## Argument Reference

* `id` (Required) — Integration ID.
* `project_id` (Optional) — Blast project ID. Overrides the provider default. Integrations are tenant-wide; this field is accepted but ignored by the API.

## Attribute Reference

* `type` — Integration type: `SLACK`, `TEAMS`, `JIRA`, `GITHUB`, `GITLAB`, `BITBUCKET`, or `WEBHOOK`.
* `name` — Internal name of the integration.
* `display_name` — Product display name (e.g. "Slack").
* `status` — `ACTIVE`: last check passed. `INACTIVE`: last check failed. `DISABLED`: turned off in Blast.
* `connected` — `true` when `status` is `ACTIVE`.
* `last_tested_at` — Timestamp of the last connection check (UTC). `null` if never checked.
* `last_error_message` — Why the last check failed. `null` when no error.
* `last_error_at` — Timestamp of the last failed check (UTC). `null` when no error.
* `last_edited_at` — Timestamp of the last configuration change (UTC). `null` if never edited.
