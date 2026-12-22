#!/usr/bin/env bash
# End-to-end lifecycle test of the provider against the in-memory mock API.
# Usage: scripts/e2e_mock.sh [terraform|tofu binary]   (default: terraform)
set -euo pipefail
TF=${1:-terraform}
ROOT=$(cd "$(dirname "$0")/.." && pwd)
WORK=$(mktemp -d)
BIN="$WORK/bin"; mkdir -p "$BIN"
trap 'kill $MOCK_PID 2>/dev/null || true; rm -rf "$WORK"' EXIT

(cd "$ROOT" && go build -o "$BIN/terraform-provider-blast" . && go build -o "$WORK/mockserver" ./tools/mockserver)
"$WORK/mockserver" -addr 127.0.0.1:18089 >"$WORK/mock.log" 2>&1 & MOCK_PID=$!
sleep 1

cat >"$WORK/tfrc" <<RC
provider_installation {
  dev_overrides {
    "registry.terraform.io/blast-security/blast" = "$BIN"
    "registry.opentofu.org/blast-security/blast" = "$BIN"
  }
  direct {}
}
RC
export TF_CLI_CONFIG_FILE="$WORK/tfrc" TF_IN_AUTOMATION=1
export BLAST_API_URL=http://127.0.0.1:18089 BLAST_TOKEN_URL=http://127.0.0.1:18089/auth/v1/token
export BLAST_CLIENT_ID=test BLAST_CLIENT_SECRET=test NO_PROXY=127.0.0.1,localhost
cp "$ROOT/examples/complete/main.tf" "$WORK/"
cd "$WORK"

step() { echo; echo "=== $*"; }
expect_clean() {
  if ! "$TF" plan -no-color -detailed-exitcode "$@" >plan.out 2>&1; then
    cat plan.out; echo "FAIL: expected an empty plan"; exit 1
  fi
  echo "ok: no changes"
}
expect_plan() { # $1 = grep pattern that must appear in the plan
  local pat=$1; shift
  "$TF" plan -no-color "$@" >plan.out 2>&1 || true
  grep -q -- "$pat" plan.out || { cat plan.out; echo "FAIL: expected '$pat'"; exit 1; }
  echo "ok: plan contains '$pat'"
}

step "create (delivery_mode=task)"; "$TF" apply -auto-approve -no-color >/dev/null; expect_clean
step "switch to open_pr in place"; expect_plan "2 to change" -var pr_mode=open_pr
"$TF" apply -auto-approve -no-color -var pr_mode=open_pr >/dev/null; expect_clean -var pr_mode=open_pr
"$TF" output -json > outputs.json
grep -q 'github.com/acme/infra/pull' outputs.json || { echo "FAIL: PR URL not recorded"; exit 1; }
echo "ok: PR URL recorded"

step "exclusion in-place update"
sed -i 's/Security team emergency access/Updated note/' main.tf
expect_plan "1 to change" -var pr_mode=open_pr
"$TF" apply -auto-approve -no-color -var pr_mode=open_pr >/dev/null; expect_clean -var pr_mode=open_pr

step "expiration change forces replace"
sed -i 's/2027-12-31/2028-06-30/' main.tf
expect_plan "expiration_date.*forces replacement" -var pr_mode=open_pr
"$TF" apply -auto-approve -no-color -var pr_mode=open_pr >/dev/null; expect_clean -var pr_mode=open_pr

step "second open control change -> 409 with hint"
cat > dup.tf <<'TF'
resource "blast_security_control_change" "dup" {
  security_control_id = "sc-1"
  policy              = data.blast_security_control.baseline.policy
}
TF
if "$TF" apply -auto-approve -no-color -var pr_mode=open_pr >apply.out 2>&1; then echo "FAIL: expected 409"; exit 1; fi
grep -q "already has an open control-change task" apply.out && echo "ok: 409 surfaced with hint"
rm dup.tf; "$TF" apply -auto-approve -no-color -var pr_mode=open_pr >/dev/null

step "import round-trip"
EXC=$("$TF" output -raw exclusion_id)
DEP=$("$TF" output -json deployment_task | sed -E 's/.*"id":"([^"]+)".*/\1/')
CC=$("$TF" output -json control_change_task | sed -E 's/.*"id":"([^"]+)".*/\1/')
for r in blast_exclusion.break_glass blast_guardrail_deployment.baseline_scp blast_security_control_change.baseline_attach; do
  "$TF" state rm -no-color "$r" >/dev/null
done
"$TF" import -no-color -var pr_mode=open_pr blast_exclusion.break_glass "$EXC" >/dev/null
"$TF" import -no-color -var pr_mode=open_pr blast_guardrail_deployment.baseline_scp "$DEP" >/dev/null
"$TF" import -no-color -var pr_mode=open_pr blast_security_control_change.baseline_attach "$CC" >/dev/null
"$TF" plan -no-color -var pr_mode=open_pr >plan.out 2>&1 || true
if grep -q "must be replaced" plan.out; then cat plan.out; echo "FAIL: import caused replacement"; exit 1; fi
echo "ok: imports do not force replacement"
"$TF" apply -auto-approve -no-color -var pr_mode=open_pr >/dev/null; expect_clean -var pr_mode=open_pr

step "back to task mode replaces task-backed resources"
expect_plan "2 to add, 0 to change, 2 to destroy"

step "destroy"
"$TF" destroy -auto-approve -no-color -var pr_mode=open_pr >/dev/null
grep -c "DELETE /api/v1/external/" "$WORK/mock.log" | xargs echo "ok: DELETE calls:"

# ---------- automation rules (examples/automation-rules) ----------
mkdir "$WORK/automation" && cp "$ROOT/examples/automation-rules/main.tf" "$WORK/automation/" && cd "$WORK/automation"
edit() { perl -pi -e "$1" main.tf; } # portable in-place edit (macOS and Linux)

step "automation rules: create, then no drift from API defaults (# in channel, EQUAL, 180 days)"
"$TF" apply -auto-approve -no-color >/dev/null; expect_clean

step "automation rules: in-place update"
edit 's/Blocked by Blast/Blocked by Blast, see the console/'
expect_plan "1 to change"
"$TF" apply -auto-approve -no-color >/dev/null; expect_clean

step "automation rules: trigger change forces replace"
edit 's/"COVERAGE_DECREASED"/"NEW_GUARDRAILS_ADDED"/'
expect_plan "trigger.*forces replacement"
"$TF" apply -auto-approve -no-color >/dev/null; expect_clean

step "automation rules: a field the trigger does not offer is rejected by the API, with every problem listed"
cat > bad.tf <<'TF'
resource "blast_automation_rule" "bad" {
  name       = "bad"
  trigger    = "COVERAGE_DECREASED"
  conditions = { security_control_ids = { values = ["sc-1"] } }
  slack      = { channel = "#x" }
}
TF
if "$TF" apply -auto-approve -no-color >apply.out 2>&1; then cat apply.out; echo "FAIL: expected a 400"; exit 1; fi
tr "\n" " " < apply.out > apply.flat # one line: Terraform wraps long errors
grep -q "conditions: not *offered by *COVERAGE_DECREASED" apply.flat || { cat apply.out; echo "FAIL: API error not surfaced"; exit 1; }
echo "ok: API error surfaced"
rm bad.tf

step "automation rules: import round-trip"
RULE=$("$TF" output -raw blocked_to_channel_id)
"$TF" state rm -no-color blast_automation_rule.blocked_to_channel >/dev/null
"$TF" import -no-color blast_automation_rule.blocked_to_channel "$RULE" >/dev/null
"$TF" plan -no-color >plan.out 2>&1 || true
if grep -q "must be replaced" plan.out; then cat plan.out; echo "FAIL: import caused replacement"; exit 1; fi
echo "ok: import does not force replacement"
"$TF" apply -auto-approve -no-color >/dev/null; expect_clean

step "automation rules: empty values are rejected at plan time"
cat > empty.tf <<'TF'
resource "blast_automation_rule" "empty_slack" {
  name    = "empty"
  trigger = "COVERAGE_DECREASED"
  slack   = {}
}
resource "blast_automation_rule" "empty_lists" {
  name       = "empty"
  trigger    = "BLOCKED_ACTIVITY"
  conditions = {}
  slack      = { use_notification_routing_rules = true, allow_exclusion_request = true, allow_request_for = [] }
}
TF
if "$TF" plan -no-color >plan.out 2>&1; then cat plan.out; echo "FAIL: empty values were accepted"; exit 1; fi
tr "\n" " " < plan.out > plan.flat # one line: Terraform wraps long errors
for want in "slack must set at least one attribute" "conditions must set at least one attribute" "at least 1"; do
  grep -q "$want" plan.flat || { cat plan.out; echo "FAIL: missing error: $want"; exit 1; }
done
echo "ok: slack = {}, conditions = {} and allow_request_for = [] are rejected"
rm empty.tf

step "automation rules: console-only changes are never deleted silently"
puts() { grep -c "PUT /api/v1/external/automations/$RULE" "$WORK/mock.log" || true; }
curl -sf -X POST -H "Authorization: Bearer mock-token" "$BLAST_API_URL/api/v1/external/_mock/automations/$RULE/console-changes" >/dev/null

# Naming one console change, with nothing else changed, is Terraform-only: no API call.
before=$(puts)
perl -0pi -e 's/(resource "blast_automation_rule" "blocked_to_channel" \{\n)/$1  delete_console_changes = ["WEBHOOK"]\n/' main.tf
"$TF" apply -auto-approve -no-color >/dev/null; expect_clean
[ "$(puts)" = "$before" ] || { echo "FAIL: changing only delete_console_changes called the API"; exit 1; }
echo "ok: setting delete_console_changes alone makes no API call"

# A real change that would also delete an unnamed console change is refused, naming only that one.
edit 's/Blocked by Blast, see the console/Blocked by Blast, see the console (v2)/'
if "$TF" plan -no-color >plan.out 2>&1; then cat plan.out; echo "FAIL: plan should refuse to delete sec-oncall"; exit 1; fi
tr "\n" " " < plan.out > plan.flat
grep -q "would remove: sec-oncall\." plan.flat || { cat plan.out; echo "FAIL: error should name only sec-oncall"; exit 1; }
echo "ok: refused, naming only the unlisted sec-oncall"

# Naming both lets the update through and deletes exactly those.
perl -pi -e 's/delete_console_changes = \["WEBHOOK"\]/delete_console_changes = ["WEBHOOK", "sec-oncall"]/' main.tf
"$TF" apply -auto-approve -no-color >/dev/null; expect_clean
"$TF" state show -no-color blast_automation_rule.blocked_to_channel > state.txt
grep -qE 'unmanaged_actions += \[\]' state.txt || { cat state.txt; echo "FAIL: console actions still present"; exit 1; }
echo "ok: with both named, the update goes through and removes them"

# Names, not instances: while the list stays, a same-named change added later is deleted too (why
# the docs say to remove the list right after the apply that uses it).
curl -sf -X POST -H "Authorization: Bearer mock-token" "$BLAST_API_URL/api/v1/external/_mock/automations/$RULE/console-changes" >/dev/null
edit 's/see the console \(v2\)/see the console (v3)/'
"$TF" apply -auto-approve -no-color >/dev/null; expect_clean
"$TF" state show -no-color blast_automation_rule.blocked_to_channel > state.txt
grep -qE 'unmanaged_actions += \[\]' state.txt || { cat state.txt; echo "FAIL: a later same-named console change was kept"; exit 1; }
echo "ok: a later same-named console change is deleted while the list stays (documented)"

# Removing the list afterwards is Terraform-only too.
before=$(puts)
perl -0pi -e 's/  delete_console_changes = \[[^\]]*\]\n//' main.tf
"$TF" apply -auto-approve -no-color >/dev/null; expect_clean
[ "$(puts)" = "$before" ] || { echo "FAIL: removing delete_console_changes called the API"; exit 1; }
echo "ok: removing delete_console_changes makes no API call"

step "automation rules: bare-ID import + explicit project_id equal to the provider default plans no replacement"
"$TF" state rm -no-color blast_automation_rule.blocked_to_channel >/dev/null
BLAST_PROJECT_ID=prj-e2e "$TF" import -no-color blast_automation_rule.blocked_to_channel "$RULE" >/dev/null
edit 's/(trigger = "BLOCKED_ACTIVITY")/$1\n  project_id = "prj-e2e"/'
BLAST_PROJECT_ID=prj-e2e "$TF" plan -no-color >plan.out 2>&1 || true
if grep -q "blocked_to_channel must be replaced" plan.out; then cat plan.out; echo "FAIL: explicit project_id after bare import forced replacement"; exit 1; fi
echo "ok: no replacement"
grep -q "blocked_with_exclusion_requests must be replaced" plan.out || { cat plan.out; echo "FAIL: a rule created in All Cloud Units must be replaced when its effective project changes"; exit 1; }
echo "ok: a real project change still replaces"
edit 's/\n  project_id = "prj-e2e"//; s/^  project_id = "prj-e2e"\n//'

step "automation rules: the data source reports what the resource stores (defaults are null)"
cat > ds.tf <<'TF'
data "blast_automation_rule" "copy" {
  id = blast_automation_rule.blocked_to_channel.id
}
output "ds_slack" { value = data.blast_automation_rule.copy.slack }
output "res_slack" { value = blast_automation_rule.blocked_to_channel.slack }
output "ds_operator" { value = coalesce(data.blast_automation_rule.copy.conditions.security_control_ids.operator, "<null>") }
TF
"$TF" apply -auto-approve -no-color >/dev/null
# The resource keeps the configured "#sec-alerts"; the API (and data source) says "sec-alerts". Both plan clean.
[ "$("$TF" output -json ds_slack | tr -d '#')" = "$("$TF" output -json res_slack | tr -d '#')" ] || { "$TF" output; echo "FAIL: data source slack differs from the resource"; exit 1; }
[ "$("$TF" output -raw ds_operator)" = "<null>" ] || { "$TF" output; echo "FAIL: default operator should be null in the data source"; exit 1; }
echo "ok: data source and resource agree"
rm ds.tf; "$TF" apply -auto-approve -no-color >/dev/null

step "automation rules: reads survive 502/504 from an overloaded API (retries)"
curl -sf -X POST -H "Authorization: Bearer mock-token" "$BLAST_API_URL/api/v1/external/_mock/fail-next-gets?status=502&count=3" >/dev/null
expect_clean
curl -sf -X POST -H "Authorization: Bearer mock-token" "$BLAST_API_URL/api/v1/external/_mock/fail-next-gets?status=504&count=2" >/dev/null
expect_clean
grep -c "mock: injected" "$WORK/mock.log" | xargs echo "ok: plans stayed clean through injected failures:"

step "automation rules: destroy"
"$TF" destroy -auto-approve -no-color >/dev/null
grep -c "DELETE /api/v1/external/automations/" "$WORK/mock.log" | xargs echo "ok: automation DELETE calls:"

# ---------- data sources (examples/data-sources) ----------
mkdir "$WORK/ds" && cp "$ROOT/examples/data-sources/main.tf" "$WORK/ds/" && cd "$WORK/ds"

step "data sources: create rule and read back via data sources"
"$TF" apply -auto-approve -no-color >/dev/null; expect_clean

step "data sources: blast_automation_rule matches created rule"
RULE_ID=$("$TF" output -raw automation_rule_id)
[ -n "$RULE_ID" ] || { echo "FAIL: blast_automation_rule.id is empty"; exit 1; }
echo "ok: blast_automation_rule.id=$RULE_ID"

step "data sources: blast_automation_rules returns at least one rule"
COUNT=$("$TF" output -raw automation_rules_count)
[ "$COUNT" -ge 1 ] || { echo "FAIL: blast_automation_rules returned no rules"; exit 1; }
echo "ok: blast_automation_rules.rules count=$COUNT"

step "data sources: active = false filters out the (active) rule"
DISABLED=$("$TF" output -raw disabled_rules_count)
[ "$DISABLED" -eq 0 ] || { echo "FAIL: active = false returned $DISABLED rules"; exit 1; }
echo "ok: active = false returned 0 rules"

step "data sources: blast_gaps lists the pre-seeded gap"
GAPS=$("$TF" output -raw gaps_count)
[ "$GAPS" -ge 1 ] || { echo "FAIL: blast_gaps returned no gaps"; exit 1; }
echo "ok: blast_gaps.gaps count=$GAPS"

step "data sources: blast_gap reads pre-seeded gap"
GAP_NAME=$("$TF" output -raw gap_name)
[ -n "$GAP_NAME" ] || { echo "FAIL: blast_gap.name is empty"; exit 1; }
echo "ok: blast_gap.name=$GAP_NAME"

step "data sources: blast_integration reads seeded integration"
INTG_TYPE=$("$TF" output -raw integration_type)
[ "$INTG_TYPE" = "SLACK" ] || { echo "FAIL: blast_integration.type expected SLACK, got $INTG_TYPE"; exit 1; }
echo "ok: blast_integration.type=$INTG_TYPE"

step "data sources: blast_integrations returns at least one integration"
INTG_COUNT=$("$TF" output -raw integrations_count)
[ "$INTG_COUNT" -ge 1 ] || { echo "FAIL: blast_integrations returned no integrations"; exit 1; }
echo "ok: blast_integrations.integrations count=$INTG_COUNT"

step "data sources: blast_integrations type=WEBHOOK filter works"
WH_INTG_COUNT=$("$TF" output -raw webhook_integrations_count)
[ "$WH_INTG_COUNT" -ge 1 ] || { echo "FAIL: blast_integrations type=WEBHOOK returned 0"; exit 1; }
echo "ok: blast_integrations type=WEBHOOK count=$WH_INTG_COUNT"

step "data sources: blast_webhook reads seeded webhook"
WH_NAME=$("$TF" output -raw webhook_name)
[ -n "$WH_NAME" ] || { echo "FAIL: blast_webhook.name is empty"; exit 1; }
echo "ok: blast_webhook.name=$WH_NAME"

step "data sources: blast_webhooks returns at least one webhook"
WHOOKS_COUNT=$("$TF" output -raw webhooks_count)
[ "$WHOOKS_COUNT" -ge 1 ] || { echo "FAIL: blast_webhooks returned no webhooks"; exit 1; }
echo "ok: blast_webhooks.webhooks count=$WHOOKS_COUNT"

step "data sources: destroy"
"$TF" destroy -auto-approve -no-color >/dev/null

# ---------- projects (examples/projects; tenant-scoped, no x-project-id) ----------
cd "$WORK" && mkdir "$WORK/projects" && cp "$ROOT/examples/projects/main.tf" "$WORK/projects/" && cd "$WORK/projects"

step "projects: create, then no drift"
"$TF" apply -auto-approve -no-color >/dev/null; expect_clean

step "projects: in-place update"
perl -pi -e 's/managed by Terraform/managed by Terraform (e2e)/' main.tf
expect_plan "1 to change"
"$TF" apply -auto-approve -no-color >/dev/null; expect_clean

step "projects: import round-trip"
PRJ=$("$TF" output -json project | sed -E 's/.*"id":"([^"]+)".*/\1/')
"$TF" state rm -no-color blast_project.production >/dev/null
"$TF" import -no-color blast_project.production "$PRJ" >/dev/null
expect_clean

step "projects: destroy"
"$TF" destroy -auto-approve -no-color >/dev/null
grep -c "DELETE /api/v1/external/projects/" "$WORK/mock.log" | xargs echo "ok: project DELETE calls:"
echo; echo "ALL E2E CHECKS PASSED"
