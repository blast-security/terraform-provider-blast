---
page_title: "blast_webhooks Data Source"
subcategory: ""
description: |-
  List all Blast webhooks.
---

# blast_webhooks (Data Source)

Lists all webhooks registered in Blast. Use this to discover webhook IDs, names, and URLs, or to reference a webhook from an automation rule.

Authentication secrets and header values are write-only: the API never returns them.

## Example Usage

```terraform
data "blast_webhooks" "all" {}

output "webhook_names" {
  value = [for w in data.blast_webhooks.all.webhooks : w.name]
}
```

## Argument Reference

* `project_id` (Optional) — Blast project ID. Overrides the provider default.

## Attribute Reference

* `webhooks` — List of all webhooks. Each element contains:
  * `id` — Webhook ID.
  * `integration_id` — The WEBHOOK-type integration this webhook belongs to.
  * `name` — Webhook name.
  * `payload_url` — HTTPS URL Blast posts events to.
  * `authentication_method` — Authentication method: `NONE`, `BEARER_TOKEN`, `BASIC_AUTH`, or `API_KEY`.
  * `additional_headers` — Names of the extra headers sent with every event.
  * `share_audit_logs` — Whether Blast sends audit logs to this webhook.
