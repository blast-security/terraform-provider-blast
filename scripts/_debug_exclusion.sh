#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
WORK=$(mktemp -d)
BIN="$WORK/bin"; mkdir -p "$BIN"
trap 'kill $MOCK_PID 2>/dev/null || true; rm -rf "$WORK"' EXIT

(cd "$ROOT" && go build -o "$BIN/terraform-provider-blast" . && go build -o "$WORK/mockserver" ./tools/mockserver)
"$WORK/mockserver" -addr 127.0.0.1:19089 >"$WORK/mock.log" 2>&1 & MOCK_PID=$!
sleep 1

cat >"$WORK/tfrc" <<'RC'
provider_installation {
  dev_overrides {
    "registry.terraform.io/blast-security/blast" = "BIN_PLACEHOLDER"
    "registry.opentofu.org/blast-security/blast" = "BIN_PLACEHOLDER"
  }
  direct {}
}
RC
sed -i "s|BIN_PLACEHOLDER|$BIN|g" "$WORK/tfrc"

export TF_CLI_CONFIG_FILE="$WORK/tfrc" TF_IN_AUTOMATION=1
export BLAST_API_URL=http://127.0.0.1:19089 BLAST_TOKEN_URL=http://127.0.0.1:19089/auth/v1/token
export BLAST_CLIENT_ID=test BLAST_CLIENT_SECRET=test NO_PROXY=127.0.0.1,localhost
cp "$ROOT/examples/complete/main.tf" "$WORK/"
cd "$WORK"

echo "=== initial apply"
terraform apply -auto-approve -no-color >/dev/null 2>&1
echo "done"

echo "=== switch to open_pr"
terraform apply -auto-approve -no-color -var pr_mode=open_pr >/dev/null 2>&1
echo "done"

echo "=== patch note"
sed -i 's/Security team emergency access/Updated note/' main.tf
terraform apply -auto-approve -no-color -var pr_mode=open_pr 2>&1
echo "done"

echo ""
echo "=== exclusions in mock after apply"
curl -sf -H "Authorization: Bearer mock-token" "$BLAST_API_URL/api/v1/external/exclusions"
echo ""

echo ""
echo "=== mock.log (last 20 lines)"
tail -20 "$WORK/mock.log"

echo ""
echo "=== expect_clean plan output"
terraform plan -no-color -detailed-exitcode -var pr_mode=open_pr 2>&1 || echo "PLAN EXIT CODE: $?"
