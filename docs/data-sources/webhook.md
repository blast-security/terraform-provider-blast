---
page_title: "blast_webhook Data Source"
subcategory: ""
description: |-
  Look up a single Blast webhook by ID.
---

# blast_webhook (Data Source)

Look up a single webhook by ID. Use this to read the configuration of a registered webhook — its URL, authentication method, and additional header names.

Authentication secrets (bearer token, password, API-key value) and additional-header values are write-only: the API never returns them. Only the authentication `method`, the BASIC_AUTH `username`, and the API_KEY `header_name` are readable.

## Example Usage

```terraform
data "blast_webhook" "siem" {
  id = "<WEBHOOK_ID>"
}

output "siem_payload_url" {
  value = data.blast_webhook.siem.payload_url
}
```

## Argument Reference

* `id` (Required) — Webhook ID.
* `project_id` (Optional) — Blast project ID. Overrides the provider default.

## Attribute Reference

* `integration_id` — The WEBHOOK-type integration this webhook belongs to.
* `name` — Webhook name, unique among your webhooks.
* `payload_url` — HTTPS URL Blast posts events to.
* `authentication` — Authentication configuration. Contains:
  * `method` — `NONE`, `BEARER_TOKEN`, `BASIC_AUTH`, or `API_KEY`.
  * `username` — BASIC_AUTH user name. `null` for other methods. The password is write-only and is never returned.
  * `header_name` — API_KEY header name. `null` for other methods. The header value is write-only and is never returned.
* `additional_headers` — Names of the extra headers sent with every event. Header values are write-only and are never returned.
* `share_audit_logs` — Whether Blast sends audit logs to this webhook.
