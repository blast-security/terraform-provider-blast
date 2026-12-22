## 0.5.0 (Unreleased)

FEATURES:

* **New Data Source:** `blast_integration`: Look up a single Blast integration by ID. Returns type, status, connection state, and timestamps.
* **New Data Source:** `blast_integrations`: List all integrations, with an optional `type` filter (SLACK, TEAMS, JIRA, GITHUB, GITLAB, BITBUCKET, WEBHOOK).
* **New Data Source:** `blast_webhook`: Look up a single webhook by ID. Returns URL, authentication method (secrets are write-only and never returned), header names, and audit-log sharing setting.
* **New Data Source:** `blast_webhooks`: List all webhooks with their IDs, URLs, and authentication methods.

## 0.4.0 (December 17, 2026)

ENHANCEMENTS:

* provider: requests are retried, with exponential backoff, after a 429, 502, 503, 504 or network error (502 and 504 only for reads, updates and deletes, so a create is never sent twice). New arguments `max_retries` (default 4) and `max_parallel_requests` (default 4) cap retries and how many requests run at once, whatever `-parallelism` is.
* `data.blast_automation_rule`: new attribute `other_slack_channels`.

BUG FIXES:

* `data.blast_automation_rule`: reports values exactly as `blast_automation_rule` stores them. Settings at the API default (`operator = "EQUAL"`, `false`, `max_exclusion_duration_days = 180`) and unset values (`""`, `[]`) are now `null`, so a configuration copied from the data source plans no changes after import. If you compared these attributes to `"EQUAL"`, `false`, `180`, `""` or `[]`, compare to `null` (or use `coalesce`).

## 0.3.0 (December 1, 2026)

FEATURES:

* **New Resource:** `blast_automation_rule`: Slack and Jira notifications for blocked activity, expiring exclusions, exclusion requests, coverage drops, new guardrails and control drift (create, update in place, delete, import). Changing `trigger` replaces the rule. An update replaces the whole rule, so a plan that would delete actions or Slack channels set in the console fails and names them, unless they are listed in `delete_console_changes`. Empty blocks (`slack = {}`, `conditions = {}`, `allow_request_for = []`) are rejected at plan time.
* **New Data Source:** `blast_automation_rule`: Look up a single automation rule by ID.
* **New Data Source:** `blast_automation_rules`: List automation rules with optional `trigger` and `active` filters.
* **New Data Source:** `blast_gap`: Look up a single security gap by ID, including priority indicators and mitigation guidance.
* **New Data Source:** `blast_gaps`: List defense gaps with optional filters (`tab`, `category`, `type`, `priority_level`, `status`, `is_quick_win`, `external_key`, `name`).

BUG FIXES:

* `blast_exclusion`, `blast_guardrail_deployment`, `blast_security_control_change`: a resource is replaced only when its effective project changes. Previously, importing by bare ID and then setting `project_id` (or writing out the provider's project explicitly) planned a destroy and re-create.

## 0.2.0 (November 2, 2026)

FEATURES:

* **New Resource:** `blast_project` (create, update in place, delete, import). Requires Blast External API 1.5.
* **New Data Sources:** `blast_project`, `blast_projects`, `blast_cloud_units`

ENHANCEMENTS:

* `blast_exclusion`: `identifier` and `operator` are no longer limited to a fixed list in the provider; the Blast API validates them. Enables identifiers such as `VPC ID` (`aws:SourceVpc`) and `VPC Endpoint ID` (`aws:SourceVpce`) where your tenant supports them.

## 0.1.1 (October 25, 2026)

DOCUMENTATION:

* One Registry page per data source (`blast_exclusion`, `blast_guardrail` and `blast_security_control` were missing).

## 0.1.0 (October 25, 2026)

FEATURES:

* **New Resource:** `blast_exclusion`
* **New Resource:** `blast_guardrail_deployment` (delivery modes `task` and `open_pr`)
* **New Resource:** `blast_security_control_change` (SCP / RCP; delivery modes `task` and `open_pr`)
* **New Data Sources:** `blast_exclusion`, `blast_exclusions`, `blast_guardrail`, `blast_guardrails`, `blast_security_control`, `blast_security_controls`
